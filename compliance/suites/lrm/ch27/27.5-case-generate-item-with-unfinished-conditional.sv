// lrm: 27.5 11.4.11
// expect: error
// kind: syntax
// error-line: 7
module m;
  parameter P = 2;
  case (P) (P > 1 ? 2): begin end default: begin end endcase
endmodule
