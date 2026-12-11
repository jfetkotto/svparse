// lrm: 6.20.4
// expect: error
// kind: semantic
module m #(parameter int A = 1, localparam int B = A + 1) ();
endmodule
module n;
  m #(.A(4), .B(5)) c ();
endmodule
