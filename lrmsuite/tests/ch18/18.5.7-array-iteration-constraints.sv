// lrm: 18.5.7
// expect: pass
// Iterative constraints constrain every element of an array.
class C;
  rand int a [4];
  constraint k { foreach (a[i]) a[i] inside {[0:9]}; }
endclass
