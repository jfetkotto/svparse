// lrm: 24.3 24.7
// expect: pass
program p1; endprogram
program p2 (input logic clk, output logic o);
  int n;
  initial begin
    n = 1;
    $finish;
  end
  final $display("done");
endprogram : p2
program automatic p3; endprogram
module top; logic clk, o; p2 u (clk, o); endmodule
