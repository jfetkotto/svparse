// lrm: 13.5.2
// expect: error
// kind: semantic
// error-line: 10
module s #(parameter int N = 8) ();
  function automatic void f(ref logic [N-1:0] x);
    x = '0;
  endfunction
  logic [7:0] v;
  initial f(v);
endmodule
module m;
  s u ();
  s #(4) w ();
endmodule
