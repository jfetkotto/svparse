// lrm: 13.3
// expect: error
// kind: syntax
// error-line: 7
// A declaration (not a prototype) needs a name (Annex A.2.7 footnote 28).
module m;
  function automatic void f(ref static var); endfunction
endmodule
