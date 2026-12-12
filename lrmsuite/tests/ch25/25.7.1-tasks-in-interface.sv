// lrm: 25.7.1 25.7
// expect: pass
// A task declared in an interface is called through the instance.
interface bus;
  logic [7:0] d;
  task automatic write(input logic [7:0] v); d = v; endtask
endinterface
module top;
  bus b ();
  initial begin
    b.write(8'h5a);
    if (b.d != 8'h5a) $error("write");
  end
endmodule
