// lrm: 13.5.2
// expect: error
// kind: semantic
// error-line: 8
module m;
  wire w;
  function automatic void f(ref logic a); endfunction
  initial f(w);
endmodule
