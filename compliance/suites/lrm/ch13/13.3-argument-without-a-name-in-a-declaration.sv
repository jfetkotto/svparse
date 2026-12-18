// lrm: 13.3
// expect: error
// kind: syntax
// error-line: 7
// Only a prototype may leave the port identifier out (Annex A.2.7 footnote 28).
module m;
  function void f(logic);
  endfunction
endmodule
