// lrm: A.1.10
// expect: pass
// A constraint block holds expressions, implications, if-else, foreach,
// solve-before, soft and disable soft; a prototype may be defined later.
class C;
  rand int a, b;
  rand int arr [4];
  constraint k {
    a > 0;
    a < 10 -> b == 1;
    if (a == 1) b < 5; else b > 5;
    foreach (arr[i]) arr[i] inside {[0:a]};
    solve a before b;
    soft b == 3;
    b dist { 1 := 1, [2:4] :/ 3 };
    unique { a, b };
  }
  constraint later;
  extern constraint ext;
endclass
constraint C::ext { disable soft b; }
