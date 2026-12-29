// lrm: 23.8 23.9
// expect: pass
// i.x is looked for in the scopes around the reference first (step a), so the
// blocks are meant and not the module i of top.
module top;
  module i;
  endmodule
  i u();
  sub s();
endmodule
module sub;
  initial begin : b
    begin : i
      int x;
      i.x = 2;
    end
  end
  task t;
    begin : i
      int x;
      i.x = 2;
    end
  endtask
endmodule
