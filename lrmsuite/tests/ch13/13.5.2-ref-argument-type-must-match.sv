// lrm: 13.5.2
// expect: error
// kind: semantic
// error-line: 8
module m;
  function automatic void f(ref int a); endfunction
  logic [7:0] v;
  initial f(v);
endmodule
