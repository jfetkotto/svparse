// lrm: 25.10
// expect: pass
interface bus; logic d; task t; endtask endinterface
module top;
  bus b ();
  initial begin
    b.d = 1;
    b.t();
  end
endmodule
