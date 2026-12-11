// Generates golden vectors for tigr-retry from tower 0.5.3: ExponentialBackoff and TpsBudget,
// run on tokio's paused clock so that every duration is exact. Run: cargo run --quiet
use std::time::Duration;
use tokio::time::{self, Instant};
use tower::retry::backoff::{Backoff, ExponentialBackoffMaker, MakeBackoff};
use tower::retry::budget::{Budget, TpsBudget};
use tower::util::rng::Rng;

const P: u64 = 1_000_000_007;

struct Lcg(u64);
impl Lcg {
    fn next(&mut self) -> u64 {
        self.0 = (self.0 * 1103515245 + 12345) % 2147483648;
        self.0 >> 8
    }
    fn wide(&mut self, m: u64) -> u64 {
        let a = self.next();
        let b = self.next();
        ((a << 23) | b) % m
    }
    fn m53(&mut self) -> u64 {
        let a = self.next();
        let b = self.next();
        let c = self.next();
        let m = (((a << 23) | b) << 7) | (c & 127);
        if m == 0 { 1 } else { m }
    }
}

fn fold(h: u64, v: i64) -> u64 { (h * 31 + (((v + 1) % P as i64 + P as i64) % P as i64) as u64) % P }

// Feeds tower the same 53-bit draws as the Tigr tests: next_f64 = (value >> 11) / 2^53.
#[derive(Clone)]
struct Fixed(std::rc::Rc<std::cell::RefCell<Lcg>>);
impl Rng for Fixed {
    fn next_u64(&mut self) -> u64 { self.0.borrow_mut().m53() << 11 }
}

#[tokio::main(flavor = "current_thread", start_paused = true)]
async fn main() {
    println!("BACKOFF");
    // (min_ns, max_ns, jitter, steps, seed)
    let cases: Vec<(u64, u64, f64, u32, u64)> = vec![
        (50_000_000, 3_600_000_000_000, 0.99, 20000, 1),
        (1_000_000, 10_000_000_000, 0.0, 20000, 2),
        (100_000_000, 100_000_000, 0.5, 5000, 3),
        (7_000_000, 60_000_000_000, 100.0, 20000, 4),
        (1, 9_000_000_000_000_000_000, 2.5, 20000, 5),
        (250_000_000, 30_000_000_000, 0.1, 20000, 6),
    ];
    for (min, max, jitter, steps, seed) in cases {
        let rng = Fixed(std::rc::Rc::new(std::cell::RefCell::new(Lcg(seed))));
        let ctl = rng.0.clone();
        let mut maker = ExponentialBackoffMaker::new(Duration::from_nanos(min), Duration::from_nanos(max), jitter, rng).unwrap();
        let mut b = maker.make_backoff();
        let mut h = 0u64;
        for _ in 0..steps {
            // restart the sequence now and then (draws come from the same stream)
            if ctl.borrow_mut().next() % 25 == 0 {
                b = maker.make_backoff();
                h = fold(h, 7);
            }
            let t0 = Instant::now();
            let s = b.next_backoff();
            let d = s.deadline() - t0;
            h = fold(h, d.as_nanos() as i64);
        }
        println!("    [{}, {}, {:?}, {}, {}, {}],", min, max, jitter, steps, seed, h);
    }

    println!("BUDGET");
    // (ttl_s, min_per_sec, retry_percent, steps, seed, maxgap_ms)
    let cases: Vec<(u64, u32, f32, u32, u64, u64)> = vec![
        (10, 10, 0.2, 20000, 1, 400),
        (1, 0, 1.0, 20000, 2, 300),
        (1, 5, 1.0, 20000, 3, 100),
        (60, 1, 0.5, 20000, 4, 3000),
        (5, 0, 0.0, 5000, 5, 500),
        (3, 2, 2.5, 20000, 6, 250),
        (10, 100, 100.0, 20000, 7, 80),
        (2, 0, 0.1, 20000, 8, 1000),
    ];
    for (ttl, minps, pct, steps, seed, maxgap) in cases {
        let bgt = TpsBudget::new(Duration::from_secs(ttl), minps, pct);
        let mut r = Lcg(seed);
        let mut h = 0u64;
        for _ in 0..steps {
            let a = r.next();
            if a % 4 != 0 {
                let gap = r.wide(maxgap * if a % 50 == 0 { 40 } else { 1 });
                time::advance(Duration::from_millis(gap)).await;
            }
            if r.next() % 3 != 0 {
                bgt.deposit();
                h = fold(h, 5);
            } else {
                h = fold(h, bgt.withdraw() as i64);
            }
        }
        println!("    [{}, {}, {:?}, {}, {}, {}, {}],", ttl, minps, pct, steps, seed, maxgap, h);
    }
}