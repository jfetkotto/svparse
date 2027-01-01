// lrm: 27.5 11.2.1
// expect: error
// kind: semantic
// error-line: 9
module top;
  real v;
  case (2'b1x)
    2: begin : yes wire a; end
    v: begin : no wire b; end
  endcase
endmodule
