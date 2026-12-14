
interface i ();
  bit a = r();
endinterface

class C;
  virtual i ii;
  task r();
  endtask
endclass

interface j ();
  logic a;
  assert property (@($global_clock) a);
endinterface

module m;
  logic clk;
  global clocking @(posedge clk); endclocking
  class D;
    virtual j jj;
  endclass
endmodule
