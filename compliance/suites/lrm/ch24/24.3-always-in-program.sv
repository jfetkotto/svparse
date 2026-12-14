// lrm: 24.3
// expect: error
// kind: semantic
// error-line: 7
program p;
  logic clk;
  always @(posedge clk) ;
endprogram
