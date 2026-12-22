// lrm: 23.8.1
// expect: pass
// A task called by a simple name is found two levels up, in top, from each
// instance of leaf; mid declares nothing of that name.
module leaf;
  int n;
  initial begin
    n = 1;
    poke(n);
  end
endmodule
module mid;
  leaf l ();
endmodule
module top;
  task automatic poke(input int v); $display(v); endtask
  mid m ();
endmodule
