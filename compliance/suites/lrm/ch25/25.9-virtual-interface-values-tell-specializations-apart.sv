// lrm: 25.9
// expect: error
// kind: semantic
// error-line: 15
//
// drv#(4) and drv#(4, virtual bus#(5)) have the same W and differ only in the
// parameter value of the virtual interface that VIF is: the body is right for
// the first and wrong for the second.
interface bus #(int W = 8);
  logic [W-1:0] d;
endinterface
class drv #(int W = 8, type VIF = virtual bus#(W));
  VIF vif;
  virtual bus#(W) v2;
  function void f(); v2 = vif; endfunction
endclass
module m;
  drv#(4) d;
  drv#(4, virtual bus#(5)) e;
endmodule
