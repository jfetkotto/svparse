// lrm: 25.7 25.7.1 25.7.2 25.7.3 25.7.4
// expect: pass
interface bus;
  logic [7:0] d;
  task automatic write(input logic [7:0] v); d = v; endtask
  function logic [7:0] read(); return d; endfunction
  task automatic with_timing; #1; endtask
  modport m (import write, import read, export with_timing);
  modport n (import task write(input logic [7:0] v), import function logic [7:0] read());
endinterface
module top;
  bus b ();
  initial begin b.write(1); end
endmodule
