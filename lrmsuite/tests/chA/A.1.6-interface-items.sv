// lrm: A.1.6 A.1.7 A.1.8
// expect: pass
interface i (input logic clk);
  logic a, b;
  clocking cb @(posedge clk); input a; output b; endclocking
  modport mp (input a, output b, clocking cb, import t, export f);
  task t; endtask
  function void f; endfunction
  genvar g;
  initial ;
  always @(a) ;
  assign b = a;
  program p; endprogram
endinterface
program prog (input logic clk);
  logic x;
  initial ;
  final $display();
  assign x = clk;
endprogram
checker ck (logic clk, a);
  logic v;
  assert property (@(posedge clk) a);
  always_ff @(posedge clk) v <= a;
  initial ;
endchecker
