// Differential harness: tigr-cbor against ciborium.
// Usage: diff_rs <workdir>   (reads cases.txt, edge.txt; writes rs_cases.txt, rs_edge.txt)
use ciborium::value::{Integer, Value};
use std::collections::BTreeMap;
use std::fmt::Write as _;
use std::fs;

fn hex(b: &[u8]) -> String {
    let mut s = String::with_capacity(b.len() * 2);
    for x in b {
        write!(s, "{:02x}", x).unwrap();
    }
    s
}

fn unhex(s: &str) -> Option<Vec<u8>> {
    if s.len() % 2 != 0 {
        return None;
    }
    let mut out = Vec::with_capacity(s.len() / 2);
    let b = s.as_bytes();
    for i in (0..b.len()).step_by(2) {
        let h = (b[i] as char).to_digit(16)?;
        let l = (b[i + 1] as char).to_digit(16)?;
        out.push((h * 16 + l) as u8);
    }
    Some(out)
}

enum Skip {
    Simple,
    BadUtf8,
    Bad,
}

struct P<'a> {
    toks: Vec<&'a str>,
    pos: usize,
}

impl<'a> P<'a> {
    fn value(&mut self) -> Result<Value, Skip> {
        let tok = *self.toks.get(self.pos).ok_or(Skip::Bad)?;
        self.pos += 1;
        let (c, rest) = tok.split_at(1);
        match c {
            "N" => Ok(Value::Null),
            "T" => Ok(Value::Bool(true)),
            "F" => Ok(Value::Bool(false)),
            "P" => Err(Skip::Simple),
            "i" => {
                let n: i128 = rest.parse().map_err(|_| Skip::Bad)?;
                Ok(Value::Integer(Integer::try_from(n).map_err(|_| Skip::Bad)?))
            }
            "u" => {
                let n: u64 = rest.parse().map_err(|_| Skip::Bad)?;
                Ok(Value::Integer(Integer::from(n)))
            }
            "m" => {
                let n: u64 = rest.parse().map_err(|_| Skip::Bad)?;
                let v: i128 = -1 - (n as i128);
                Ok(Value::Integer(Integer::try_from(v).map_err(|_| Skip::Bad)?))
            }
            "d" => {
                let bits = u64::from_str_radix(rest, 16).map_err(|_| Skip::Bad)?;
                Ok(Value::Float(f64::from_bits(bits)))
            }
            "s" => {
                let b = unhex(rest).ok_or(Skip::Bad)?;
                match String::from_utf8(b) {
                    Ok(s) => Ok(Value::Text(s)),
                    Err(_) => Err(Skip::BadUtf8),
                }
            }
            "b" => Ok(Value::Bytes(unhex(rest).ok_or(Skip::Bad)?)),
            "A" => {
                let n: usize = rest.parse().map_err(|_| Skip::Bad)?;
                let mut v = Vec::new();
                for _ in 0..n {
                    v.push(self.value()?);
                }
                Ok(Value::Array(v))
            }
            "M" => {
                let n: usize = rest.parse().map_err(|_| Skip::Bad)?;
                let mut v = Vec::new();
                for _ in 0..n {
                    let k = self.value()?;
                    let x = self.value()?;
                    v.push((k, x));
                }
                Ok(Value::Map(v))
            }
            "X" => {
                let t: u64 = rest.parse().map_err(|_| Skip::Bad)?;
                Ok(Value::Tag(t, Box::new(self.value()?)))
            }
            _ => Err(Skip::Bad),
        }
    }
}

fn parse(n: &str) -> Result<Value, Skip> {
    let mut p = P { toks: n.split(' ').collect(), pos: 0 };
    let v = p.value()?;
    if p.pos != p.toks.len() {
        return Err(Skip::Bad);
    }
    Ok(v)
}

// `sorted` orders map entries by their notation, to compare maps whose order differs.
fn dump(v: &Value, sorted: bool, out: &mut Vec<String>) {
    match v {
        Value::Null => out.push("N".into()),
        Value::Bool(true) => out.push("T".into()),
        Value::Bool(false) => out.push("F".into()),
        Value::Integer(i) => {
            let n: i128 = (*i).into();
            if n >= 0 {
                if n <= i64::MAX as i128 {
                    out.push(format!("i{}", n));
                } else {
                    out.push(format!("u{}", n));
                }
            } else if n >= i64::MIN as i128 {
                out.push(format!("i{}", n));
            } else {
                out.push(format!("m{}", -1 - n));
            }
        }
        Value::Float(f) => out.push(format!("d{:016x}", f.to_bits())),
        Value::Bytes(b) => out.push(format!("b{}", hex(b))),
        Value::Text(s) => out.push(format!("s{}", hex(s.as_bytes()))),
        Value::Array(a) => {
            out.push(format!("A{}", a.len()));
            for x in a {
                dump(x, sorted, out);
            }
        }
        Value::Map(m) => {
            out.push(format!("M{}", m.len()));
            if sorted {
                let mut ents: Vec<String> = m
                    .iter()
                    .map(|(k, x)| {
                        let mut e = Vec::new();
                        dump(k, true, &mut e);
                        dump(x, true, &mut e);
                        e.join(" ")
                    })
                    .collect();
                ents.sort();
                out.extend(ents);
            } else {
                for (k, x) in m {
                    dump(k, false, out);
                    dump(x, false, out);
                }
            }
        }
        Value::Tag(t, x) => {
            out.push(format!("X{}", t));
            dump(x, sorted, out);
        }
        _ => out.push("?".into()),
    }
}

fn dumps(v: &Value, sorted: bool) -> String {
    let mut o = Vec::new();
    dump(v, sorted, &mut o);
    o.join(" ")
}

fn first_diff(a: &str, b: &str) -> String {
    let ta: Vec<&str> = a.split(' ').collect();
    let tb: Vec<&str> = b.split(' ').collect();
    for i in 0..ta.len().max(tb.len()) {
        let x = ta.get(i).copied().unwrap_or("<end>");
        let y = tb.get(i).copied().unwrap_or("<end>");
        if x != y {
            let cut = |s: &str| -> String { s.chars().take(40).collect() };
            return format!("token {}: expected {} got {}", i, cut(x), cut(y));
        }
    }
    "equal".into()
}

fn fdiff_hex(a: &str, b: &str) -> String {
    let n = a.chars().zip(b.chars()).take_while(|(x, y)| x == y).count();
    let cut = |s: &str| -> String { s.chars().skip(n.saturating_sub(8)).take(40).collect() };
    format!("first differing hex digit {}: tigr ..{} rust ..{}", n, cut(a), cut(b))
}

fn decode(b: &[u8]) -> Result<Value, String> {
    let mut r: &[u8] = b;
    match ciborium::de::from_reader_with_recursion_limit::<Value, _>(&mut r, 256) {
        Ok(v) => {
            if r.is_empty() {
                Ok(v)
            } else {
                Err("trailing".into())
            }
        }
        Err(e) => Err(format!("{}", e)),
    }
}

// Known, documented library differences: ciborium turns tags 2 and 3 holding a byte string into
// integers, and quiets signalling NaNs when it narrows or widens a float.
fn known_difference(note: &str) -> bool {
    note.split(' ').any(|t| {
        t == "X2" || t == "X3" || (t.starts_with('d') && t.len() == 17 && {
            let b = u64::from_str_radix(&t[1..], 16).unwrap_or(0);
            f64::from_bits(b).is_nan() && (b >> 51) & 1 == 0
        })
    })
}

struct Cat {
    name: &'static str,
    checks: usize,
    bad: usize,
    known: usize,
}

impl Cat {
    fn new(name: &'static str) -> Cat {
        Cat { name, checks: 0, bad: 0, known: 0 }
    }
    fn report(&mut self, ok: bool, line: usize, note: &str, msg: impl FnOnce() -> String) {
        self.checks += 1;
        if !ok && known_difference(note) {
            self.known += 1;
        } else if !ok {
            self.bad += 1;
            if self.bad <= 20 {
                let m = msg();
                let m: String = m.chars().take(300).collect();
                println!("RS MISMATCH {} line {}: {}", self.name, line, m);
            }
        }
    }
    fn summary(&self) {
        println!("RS SUMMARY {} checks={} mismatches={} known_library_differences={}", self.name, self.checks, self.bad, self.known);
    }
}

fn main() {
    let work = std::env::args().nth(1).expect("usage: diff_rs <workdir>");
    let cases = fs::read_to_string(format!("{}/cases.txt", work)).unwrap();
    let mut rs_cases = String::new();
    let mut enc = Cat::new("enc_preferred");
    let mut dec_pref = Cat::new("dec_preferred");
    let mut dec_core = Cat::new("dec_core");
    let mut skipped = 0usize;
    let mut skipped_simple = 0usize;
    let mut skipped_utf8 = 0usize;
    let mut nan_notes = 0usize;
    for (i, line) in cases.lines().enumerate() {
        let cols: Vec<&str> = line.split('\t').collect();
        let (note, pref, core) = (cols[0], cols[1], cols[2]);
        let v = match parse(note) {
            Ok(v) => v,
            Err(s) => {
                match s {
                    Skip::Simple => skipped_simple += 1,
                    Skip::BadUtf8 => skipped_utf8 += 1,
                    Skip::Bad => skipped += 1,
                }
                rs_cases.push_str("-\t-\n");
                continue;
            }
        };
        let mut buf = Vec::new();
        let encoded = match ciborium::ser::into_writer(&v, &mut buf) {
            Ok(()) => Some(hex(&buf)),
            Err(_) => None,
        };
        match &encoded {
            Some(h) => rs_cases.push_str(&format!("{}\t-\n", h)),
            None => rs_cases.push_str("-\t-\n"),
        }
        if pref != "-" {
            let h = encoded.clone().unwrap_or("ERR".into());
            let is_nan = note.split(' ').any(|t| t.starts_with('d') && {
                let b = u64::from_str_radix(&t[1..], 16).unwrap_or(0);
                f64::from_bits(b).is_nan()
            });
            if is_nan && h != pref {
                nan_notes += 1;
            }
            enc.report(h == pref, i + 1, note, || format!("{}\n  {}", &note[..note.len().min(60)], fdiff_hex(pref, &h)));
            // decode Tigr's preferred bytes
            if let Some(b) = unhex(pref) {
                let d = decode(&b);
                let want = dumps(&v, false);
                dec_pref.report(
                    d.as_ref().map(|x| dumps(x, false) == want).unwrap_or(false),
                    i + 1,
                    note,
                    || format!("{}\n  {}", &note[..note.len().min(60)], match &d { Ok(x) => first_diff(&want, &dumps(x, false)), Err(e) => e.clone() }),
                );
            }
        }
        if core != "-" {
            if let Some(b) = unhex(core) {
                let d = decode(&b);
                let want = dumps(&v, true);
                dec_core.report(
                    d.as_ref().map(|x| dumps(x, true) == want).unwrap_or(false),
                    i + 1,
                    note,
                    || format!("{}\n  {}", &note[..note.len().min(60)], match &d { Ok(x) => first_diff(&want, &dumps(x, true)), Err(e) => e.clone() }),
                );
            }
        }
    }
    fs::write(format!("{}/rs_cases.txt", work), rs_cases).unwrap();
    println!(
        "RS INFO cases skipped: simple={} invalid_utf8={} other={}; encode mismatches on NaN-bearing values={}",
        skipped_simple, skipped_utf8, skipped, nan_notes
    );
    enc.summary();
    dec_pref.summary();
    dec_core.summary();

    // Decision on edge inputs
    let mut out = String::new();
    let mut hist: BTreeMap<&str, usize> = BTreeMap::new();
    for f in ["edge.txt", "edge_utf8.txt"] {
        let text = fs::read_to_string(format!("{}/{}", work, f)).unwrap();
        let mut o = String::new();
        for line in text.split('\n').take(text.matches('\n').count()) {
            match unhex(line) {
                None => o.push_str("ERR\n"),
                Some(b) => match decode(&b) {
                    Ok(v) => {
                        *hist.entry("ok").or_insert(0) += 1;
                        o.push_str(&format!("OK\t{}\n", dumps(&v, false)));
                    }
                    Err(_) => {
                        *hist.entry("err").or_insert(0) += 1;
                        o.push_str("ERR\n");
                    }
                },
            }
        }
        let name = if f == "edge.txt" { "rs_edge.txt" } else { "rs_edge_utf8.txt" };
        fs::write(format!("{}/{}", work, name), o).unwrap();
        out.push_str(name);
        out.push(' ');
    }
    println!("RS INFO edge decisions: {:?} -> {}", hist, out);
}
