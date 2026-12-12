// lrm: A.1.6
// expect: pass
// An interface holds clocking blocks, modports, subroutines, genvars,
// processes and nested programs.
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
