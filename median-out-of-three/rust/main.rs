use std::io::{self, BufRead};

fn main() {
    let mut input = String::new();
    io::stdin().lock().read_line(&mut input).unwrap();

    let mut numbers: [i32; 3] = [0; 3];
    input
        .split_whitespace()
        .zip(numbers.iter_mut())
        .for_each(|(token, slot)| *slot = token.parse().unwrap());

    numbers.sort();
    println!("{}", numbers[1]);
}
