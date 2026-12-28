// lrm: 14.16, 6.22.1
// expect: pass
module m (input clk);
  typedef enum {A, B} state_t;
  typedef struct {int a;} pair_t;
  state_t e, f;
  pair_t s, r;
  clocking cb @(posedge clk);
    output e;
    inout s;
    output x = f;
  endclocking
  initial begin
    cb.e <= A;
    cb.x <= e;
    cb.s <= r;
    m.cb.e <= state_t'(1);
  end
endmodule
