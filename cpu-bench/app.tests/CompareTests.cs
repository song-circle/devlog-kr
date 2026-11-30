using System.Text.Json;
using CpuBench.App;
using Xunit;

public class CompareTests
{
    [Theory]
    [InlineData("Intel(R) Core(TM) i5-14400F", "intel core i5-14400f")]
    [InlineData("13th Gen Intel(R) Core(TM) i7-13700K", "intel core i7-13700k")]
    [InlineData("Intel(R) Core(TM) i7-8700 CPU @ 3.20GHz", "intel core i7-8700")]
    [InlineData("Intel(R) Core(TM) Ultra 7 155H", "intel core ultra 7 155h")]
    [InlineData("AMD Ryzen 7 7800X3D 8-Core Processor", "amd ryzen 7 7800x3d")]
    [InlineData("AMD Ryzen 5 5600G with Radeon Graphics", "amd ryzen 5 5600g")]
    [InlineData("  AMD Ryzen 9 7950X 16-Core Processor  ", "amd ryzen 9 7950x")]
    public void KeyDropsVendorNoise(string cpu, string key) => Assert.Equal(key, Compare.Key(cpu));

    [Fact]
    public void KeyKeepsDifferentModelsApart() =>
        Assert.NotEqual(Compare.Key("Intel(R) Core(TM) i5-14400F"), Compare.Key("Intel(R) Core(TM) i5-14400"));

    private static readonly Compare.Table T = Compare.Parse("""
        {"score_version":2,"updated":"2026-11-30","cpus":[
          {"cpu":"Intel(R) Core(TM) i5-14400F","samples":[
            {"single":1500,"multi":1600,"source":"a"},{"single":1540,"multi":1620,"source":"b"},{"single":1400,"multi":1500,"source":"c"}]}]}
        """);

    [Fact]
    public void ComparesWithTheMedianOfTheSameCpu()
    {
        var r = Compare.Against(T, "13th Gen Intel(R) Core(TM) i5-14400F", 2, 1500, 1200)!;
        Assert.NotNull(r.Row);
        Assert.Equal(1500, r.SingleMedian);
        Assert.Equal(1600, r.MultiMedian);
        Assert.Equal(100, r.SinglePercent, 6);
        Assert.Equal(75, r.MultiPercent, 6);
        Assert.Equal("평균 수준", Compare.Word(r.SinglePercent));
        Assert.Equal("느린 편", Compare.Word(r.MultiPercent));
        Assert.Contains("기록 3건 중앙값", Compare.InWords(r, "i5"));
        Assert.Contains("진단", Compare.InWords(r, "i5"));
    }

    [Fact]
    public void UnknownCpuAndOtherScoreVersion()
    {
        var r = Compare.Against(T, "AMD Ryzen 5 5600X 6-Core Processor", 2, 1000, 1000)!;
        Assert.Null(r.Row);
        Assert.Contains("결과 보내기", Compare.InWords(r, "AMD Ryzen 5 5600X"));
        Assert.Null(Compare.Against(T, "Intel(R) Core(TM) i5-14400F", 1, 1500, 1600));
    }

    [Fact]
    public void MedianOfEvenCount() => Assert.Equal(1520.0, Compare.Median(new[] { 1500.0, 1540.0 }));

    [Fact]
    public void BuiltinTableLoadsAndHasTheDevPc()
    {
        var t = Compare.Builtin();
        Assert.Equal(2, t.ScoreVersion);
        Assert.Contains(t.Cpus, c => c.Key == "intel core i5-14400f" && c.Samples.Count > 0);
    }

    [Fact]
    public void ReportHasNoPersonalFieldsAndOpensAnIssue()
    {
        using var doc = JsonDocument.Parse("""
            {"score_version":2,"cpu":"Intel(R) Core(TM) i5-14400F","single":1538.4,"multi":1618,"valid":true,"disturbed":false,
             "max_others_percent":7,"items":[{"key":"int_st","value":1234.56}]}
            """);
        string rep = Compare.Report(doc.RootElement, "0.9.0", "DDR5-5600, 2채널, 32GB");
        using var parsed = JsonDocument.Parse(rep);
        var keys = parsed.RootElement.EnumerateObject().Select(p => p.Name).OrderBy(x => x).ToArray();
        Assert.Equal(new[] { "app", "cpu", "disturbed", "items", "memory", "multi", "score_version", "single", "valid" }, keys);
        Assert.Equal(1538, parsed.RootElement.GetProperty("single").GetDouble());
        string url = Compare.IssueUrl("Intel(R) Core(TM) i5-14400F", rep);
        Assert.StartsWith("https://github.com/song-circle/devlog-kr/issues/new?", url);
        Assert.Contains(Uri.EscapeDataString("2채널"), url);
    }
}
