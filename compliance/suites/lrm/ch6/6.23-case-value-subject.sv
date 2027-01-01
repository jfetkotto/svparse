// lrm: 6.23
// expect: error
// kind: semantic
// error-line: 7
module top;
  initial case (1)
    type(int): ;
  endcase
endmodule
