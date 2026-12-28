// lrm: 6.19.3, 14.16
// expect: error
// kind: semantic
// error-line: 16
interface bus (input clk);
  typedef enum {A, B} state_t;
  state_t e;
  clocking cb @(posedge clk);
    output e;
  endclocking
endinterface
module m (input clk);
  bus a (clk), b (clk);
  initial begin
    a.cb.e <= a.e;
    a.cb.e <= b.e;
  end
endmodule
