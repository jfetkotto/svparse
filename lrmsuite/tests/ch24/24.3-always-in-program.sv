// lrm: 24.3
// expect: error
// kind: semantic
program p;
  logic clk;
  always @(posedge clk) ;
endprogram
