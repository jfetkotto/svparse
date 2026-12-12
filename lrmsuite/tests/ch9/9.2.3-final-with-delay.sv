// lrm: 9.2.3
// expect: error
// kind: semantic
// error-line: 7
// A final procedure takes no time: no delay, wait or event control.
module m;
  final begin #1 $display("x"); end
endmodule
