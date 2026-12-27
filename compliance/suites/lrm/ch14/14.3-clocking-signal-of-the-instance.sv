// lrm: 14.3
// expect: pass
interface bus #(parameter int N = 4) (input logic c);
  logic [N-1:0] q;
  logic v;
  clocking cb @(posedge c);
    input q;
    input all = {v, q};
  endclocking
endinterface
module m;
  logic c;
  bus #(32) b (c);
  virtual bus #(32) h;
  logic [31:0] w;
  logic [32:0] x;
  initial begin
    {>>{w}} = b.cb.q;
    {>>{x}} = b.cb.all;
    h = b;
    {>>{w}} = h.cb.q;
  end
endmodule
