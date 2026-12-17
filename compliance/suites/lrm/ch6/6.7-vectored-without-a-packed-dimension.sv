// lrm: 6.7
// expect: error
// kind: semantic
// error-line: 8
// With vectored or scalared there shall be at least one packed dimension, and
// an unpacked dimension is not one (footnote 16 of the net_declaration syntax).
module m;
  wire vectored a [3:0];
endmodule
