using System.Globalization;
using System.IO;
using System.Reflection;
using System.Text;
using System.Text.Json;
using System.Text.RegularExpressions;

namespace CpuBench.App;

/// <summary>
/// 같은 CPU와 비교: 앱 안에 들어 있는 기준표(reference.json)에서 같은 CPU의 점수 기록을 찾아
/// 내 점수가 그 중앙값의 몇 %인지 알려 준다. 서버 없이 배포 파일에 표를 넣고, 표는 개발자 측정과
/// 시청자가 보내 준 결과로 버전마다 채운다. 인터넷에 접속하지 않는다.
/// </summary>
public static class Compare
{
    public sealed record Sample(double Single, double Multi, string Source);
    public sealed record CpuRow(string Cpu, string Key, List<Sample> Samples);
    public sealed record Table(int ScoreVersion, string Updated, List<CpuRow> Cpus);

    /// <summary>비교 결과. Row가 null이면 이 CPU 기록이 아직 없다.</summary>
    public sealed record Result(CpuRow? Row, double SingleMedian, double MultiMedian, double SinglePercent, double MultiPercent);

    /// <summary>같은 CPU 평균과 이만큼 차이 나면 "빠른 편/느린 편". 같은 PC를 다시 재도 몇 % 흔들리므로 넉넉하게.</summary>
    public const double Band = 7.0;

    private static readonly Regex[] Noise =
    {
        new(@"\((r|tm|c)\)", RegexOptions.IgnoreCase),
        new(@"\b\d+(st|nd|rd|th)\s+gen(eration)?\b", RegexOptions.IgnoreCase),
        new(@"@.*$"),
        new(@"\b\d+-core\b", RegexOptions.IgnoreCase),
        new(@"\b(cpu|processor)\b", RegexOptions.IgnoreCase),
        new(@"\bw(ith|/)\s+radeon.*$", RegexOptions.IgnoreCase),
    };

    /// <summary>
    /// CPU 이름을 비교용 키로: "13th Gen Intel(R) Core(TM) i7-13700K" → "intel core i7-13700k",
    /// "AMD Ryzen 7 7800X3D 8-Core Processor" → "amd ryzen 7 7800x3d".
    /// </summary>
    public static string Key(string cpu)
    {
        string s = cpu;
        foreach (var r in Noise) s = r.Replace(s, " ");
        return Regex.Replace(s.ToLowerInvariant(), @"\s+", " ").Trim();
    }

    public static Table Parse(string json)
    {
        using var doc = JsonDocument.Parse(json);
        var r = doc.RootElement;
        var rows = r.GetProperty("cpus").EnumerateArray().Select(c =>
        {
            string cpu = c.GetProperty("cpu").GetString() ?? "";
            var samples = c.GetProperty("samples").EnumerateArray().Select(x => new Sample(
                x.GetProperty("single").GetDouble(), x.GetProperty("multi").GetDouble(), x.GetProperty("source").GetString() ?? "")).ToList();
            return new CpuRow(cpu, Key(cpu), samples);
        }).ToList();
        return new Table(r.GetProperty("score_version").GetInt32(), r.GetProperty("updated").GetString() ?? "", rows);
    }

    /// <summary>앱에 들어 있는 기준표</summary>
    public static Table Builtin()
    {
        using var s = Assembly.GetExecutingAssembly().GetManifestResourceStream("CpuBench.App.reference.json")
                      ?? throw new InvalidOperationException("reference.json 리소스가 없습니다");
        using var rd = new StreamReader(s, Encoding.UTF8);
        return Parse(rd.ReadToEnd());
    }

    public static double Median(IEnumerable<double> xs)
    {
        var a = xs.OrderBy(x => x).ToArray();
        if (a.Length == 0) return double.NaN;
        return a.Length % 2 == 1 ? a[a.Length / 2] : (a[a.Length / 2 - 1] + a[a.Length / 2]) / 2;
    }

    /// <summary>같은 점수 체계, 같은 CPU의 기록과 비교. 점수 체계가 다르면 비교하지 않는다(null).</summary>
    public static Result? Against(Table t, string cpu, int scoreVersion, double single, double multi)
    {
        if (scoreVersion != t.ScoreVersion) return null;
        string key = Key(cpu);
        var row = t.Cpus.FirstOrDefault(c => c.Key == key && c.Samples.Count > 0);
        if (row is null) return new Result(null, double.NaN, double.NaN, double.NaN, double.NaN);
        double ms = Median(row.Samples.Select(x => x.Single)), mm = Median(row.Samples.Select(x => x.Multi));
        return new Result(row, ms, mm, single / ms * 100, multi / mm * 100);
    }

    public static string Word(double percent) =>
        percent >= 100 + Band ? "빠른 편" : percent <= 100 - Band ? "느린 편" : "평균 수준";

    /// <summary>점수 카드에 붙는 한두 줄</summary>
    public static string InWords(Result r, string cpu)
    {
        if (r.Row is null)
            return $"같은 CPU 비교: {cpu}의 기록이 아직 기준표에 없습니다. [결과 보내기]로 보내 주시면 다음 버전에 넣습니다.";
        int n = r.Row.Samples.Count;
        string basis = n == 1 ? "기록 1건(참고용)" : n < 3 ? $"기록 {n}건 중앙값(참고용)" : $"기록 {n}건 중앙값";
        var sb = new StringBuilder();
        sb.Append(CultureInfo.InvariantCulture, $"같은 CPU {basis} 대비: 싱글 {r.SinglePercent:0}% · 멀티 {r.MultiPercent:0}%");
        sb.Append(CultureInfo.InvariantCulture, $" — 싱글 {Word(r.SinglePercent)}, 멀티 {Word(r.MultiPercent)}");
        if (r.SinglePercent <= 100 - Band || r.MultiPercent <= 100 - Band)
            sb.Append(". 위쪽 진단(전원·메모리·발열·백그라운드)에서 이유를 찾아보세요");
        return sb.ToString();
    }

    /// <summary>
    /// [결과 보내기]에 담을 내용. 이름·PC 이름·사용자 이름·IP 같은 개인 정보는 넣지 않는다.
    /// 보내기 전에 이 글을 그대로 보여 주고, 실제 제출은 사용자가 GitHub 화면에서 한다.
    /// </summary>
    public static string Report(JsonElement score, string appVersion, string? memory)
    {
        var o = new Dictionary<string, object?>
        {
            ["app"] = appVersion,
            ["score_version"] = score.GetProperty("score_version").GetInt32(),
            ["cpu"] = score.GetProperty("cpu").GetString(),
            ["single"] = Math.Round(score.GetProperty("single").GetDouble()),
            ["multi"] = Math.Round(score.GetProperty("multi").GetDouble()),
            ["valid"] = score.GetProperty("valid").GetBoolean(),
            ["disturbed"] = score.TryGetProperty("disturbed", out var d) && d.GetBoolean(),
            ["memory"] = memory,
            ["items"] = score.GetProperty("items").EnumerateArray().ToDictionary(
                it => it.GetProperty("key").GetString() ?? "", it => Math.Round(it.GetProperty("value").GetDouble(), 1)),
        };
        return JsonSerializer.Serialize(o, new JsonSerializerOptions { WriteIndented = true, Encoder = System.Text.Encodings.Web.JavaScriptEncoder.UnsafeRelaxedJsonEscaping });
    }

    /// <summary>보내는 글에 붙이는 메모리 구성("DDR5-5600, 2채널, 32GB"). 점수 차이를 설명하는 데 필요해서 넣는다.</summary>
    public static string? MemorySpec(JsonElement? info)
    {
        if (info is not JsonElement i || !i.TryGetProperty("memory", out var mem)) return null;
        var mods = mem.GetProperty("modules").EnumerateArray().Where(m => m.GetProperty("size_bytes").GetInt64() > 0).ToList();
        if (mods.Count == 0) return null;
        int ch = mem.GetProperty("channels").GetInt32();
        int speed = mods.Min(m => m.GetProperty("configured_speed").GetInt32());
        long gb = mods.Sum(m => m.GetProperty("size_bytes").GetInt64()) >> 30;
        return $"{mods[0].GetProperty("type").GetString()}-{speed}, {ch}채널, {gb}GB";
    }

    public const string Repo = "https://github.com/song-circle/devlog-kr";

    /// <summary>제목·본문을 채운 GitHub 새 이슈 주소. 브라우저에서 사용자가 확인하고 제출한다.</summary>
    public static string IssueUrl(string cpu, string report) =>
        $"{Repo}/issues/new?labels={Uri.EscapeDataString("cpu-bench 기록")}&title={Uri.EscapeDataString($"[기록] {cpu}")}&body=" +
        Uri.EscapeDataString("cpu-bench 앱의 [결과 보내기]로 만든 글입니다. 아래 내용이 기준표(같은 CPU 비교)에 들어갑니다.\n\n```json\n" + report + "\n```\n");
}
