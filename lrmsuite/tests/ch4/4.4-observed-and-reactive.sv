// lrm: 4.4.2.5 4.4.2.6 4.4.2.7 4.4.2.8 4.4.2.9
// expect: pass
program p (input logic clk);
  logic a;
  clocking cb @(posedge clk); output a; endclocking
  initial begin
    cb.a <= 1;
    $strobe("x");
    $monitor("x");
    #1 a = 0;
  end
  final $display("done");
endprogram
