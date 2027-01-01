// lrm: 20.7 11.2.1
// expect: error
// kind: semantic
// error-line: 9
module top;
  int b[];
  case (1.5)
    1.5: ;
    $size(b): ;
  endcase
endmodule
