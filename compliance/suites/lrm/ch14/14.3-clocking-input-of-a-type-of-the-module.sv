// lrm: 14.3, 6.22.1
// expect: pass
interface bus (input clk);
  typedef enum logic [1:0] {A, B} state_t;
  typedef struct {int a; state_t s;} pair_t;
  state_t e, f;
  pair_t p, q;
  clocking cb @(posedge clk);
    input e, p;
    input y = e;
  endclocking
  task sample;
    f = cb.e;
    f = cb.y;
    q = cb.p;
  endtask
endinterface
module m (input clk);
  bus b (clk);
  initial begin
    b.f = b.cb.e;
    b.f = b.cb.p.s;
    b.q = b.cb.p;
  end
endmodule
