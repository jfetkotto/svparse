// lrm: 24.3
// expect: pass
program p (input logic clk);
  parameter P = 1;
  logic a;
  wire w;
  assign w = a;
  task t; endtask
  function void f; endfunction
  class C; endclass
  covergroup cg; endgroup
  clocking cb @(posedge clk); input a; endclocking
  default clocking cb;
  initial begin
    ##1;
    a = 1;
  end
endprogram
