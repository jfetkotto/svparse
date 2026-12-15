// lrm: 17.6
// expect: pass
checker c (logic clk, input logic [1:0] v);
  covergroup cg @(posedge clk);
    coverpoint v;
  endgroup
  cg cg_inst = new;
endchecker
