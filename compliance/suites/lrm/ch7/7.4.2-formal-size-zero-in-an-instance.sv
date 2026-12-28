// lrm: 7.4.2
// expect: error
// kind: semantic
// error-line: 6
module s #(parameter int N = 2) ();
  function automatic int f(int a [N]);
    return a[0];
  endfunction
endmodule
module m;
  s u ();
  s #(0) v ();
endmodule
