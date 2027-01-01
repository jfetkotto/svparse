// lrm: 11.3
// expect: error
// kind: semantic
// error-line: 7
module top;
  shortreal value;
  initial if (1 !== value) $display("different");
endmodule
