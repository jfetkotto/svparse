// lrm: 25.7.2 25.7
// expect: pass
// A modport imports an interface task, so a module using the modport can call
// it.
interface bus;
  logic [7:0] d;
  task automatic write(input logic [7:0] v); d = v; endtask
  modport host (import write);
endinterface
module dev (bus.host b);
  initial b.write(1);
endmodule
module top;
  bus b ();
  dev d (b);
endmodule
