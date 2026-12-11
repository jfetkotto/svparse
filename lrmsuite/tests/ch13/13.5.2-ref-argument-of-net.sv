// lrm: 13.5.2
// expect: error
// kind: semantic
module m;
  wire w;
  function automatic void f(ref logic a); endfunction
  initial f(w);
endmodule
