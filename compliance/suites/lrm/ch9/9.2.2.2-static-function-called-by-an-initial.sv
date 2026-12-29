// lrm: 9.2.2.2 13.4.2 9.5
// expect: error
// kind: semantic
// error-line: 12
// f is one variable for all calls of the static function f, so the always_comb and
// the initial both assign it. No "other process" may.
module top;
  int x, y;
  function int f(input int a); f = a; endfunction
  initial y = f(2);

  always_comb x = f(1);
endmodule
