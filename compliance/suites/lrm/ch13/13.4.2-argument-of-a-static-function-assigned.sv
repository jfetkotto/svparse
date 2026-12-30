// lrm: 13.4.2 9.2.2.2
// expect: error
// kind: semantic
// error-line: 14
// "All declared items" of a static function are "shared across all uses", so a is one
// variable, which both assign.
module top;
  int x, y;
  function int f(input int a);
    a = a + 1;
    return a;
  endfunction
  always_comb x = f(1);
  always_comb y = f(2);
endmodule
