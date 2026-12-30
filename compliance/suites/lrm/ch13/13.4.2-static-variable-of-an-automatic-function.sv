// lrm: 13.4.2 9.2.2.2
// expect: error
// kind: semantic
// error-line: 15
// A variable can be declared static within an automatic function, and is then one
// for all calls.
module top;
  int a, b, c;
  function automatic int f(int a);
    static int t;
    t = a + 1;
    return t;
  endfunction
  always_comb b = f(a);
  always_comb c = f(b);
endmodule
