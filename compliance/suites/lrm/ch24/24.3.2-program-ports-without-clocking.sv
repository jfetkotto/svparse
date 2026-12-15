// lrm: 24.3.2
// expect: pass
program p (input logic clk, input logic d, output logic q);
  initial begin
    @(posedge clk);
    q = d;
  end
endprogram
