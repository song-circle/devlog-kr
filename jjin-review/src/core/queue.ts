// 네이버 부담을 줄이는 요청 제한: 동시 실행 최대 N개, 작업 시작 사이 최소 간격.

export class RateLimitedQueue {
  private running = 0;
  private lastStart = -Infinity;
  private waiting: (() => void)[] = [];
  private timer: ReturnType<typeof setTimeout> | null = null;
  private readonly concurrency: number;
  private readonly gapMs: number;
  private readonly now: () => number;

  constructor(concurrency: number, gapMs: number, now: () => number = Date.now) {
    this.concurrency = concurrency;
    this.gapMs = gapMs;
    this.now = now;
  }

  run<T>(task: () => Promise<T>): Promise<T> {
    return new Promise<T>((resolve, reject) => {
      this.waiting.push(() => {
        task()
          .then(resolve, reject)
          .finally(() => {
            this.running--;
            this.pump();
          });
      });
      this.pump();
    });
  }

  get pending(): number {
    return this.waiting.length;
  }

  private pump(): void {
    if (this.timer || this.running >= this.concurrency || this.waiting.length === 0) return;
    const wait = this.lastStart + this.gapMs - this.now();
    if (wait > 0) {
      this.timer = setTimeout(() => {
        this.timer = null;
        this.pump();
      }, wait);
      return;
    }
    const start = this.waiting.shift()!;
    this.running++;
    this.lastStart = this.now();
    start();
    this.pump();
  }
}
