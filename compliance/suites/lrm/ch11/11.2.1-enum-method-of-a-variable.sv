// lrm: 11.2.1 6.19.5 11.4.12.1
// expect: pass
// The value of these methods does not depend on that of the variable, so they
// are constant and may be a multiplier of a vector.
module m;
  typedef enum bit [1:0] { A = 1, B, C } e_t;
  e_t e;
  e_t ea [2];
  bit [23:0] r;
  initial begin
    r = {e.num(){"H"}};
    r = {e.first(){"H"}};
    r = {(e.num() - 1){"H"}};
    r = {ea[0].num(){"H"}};
  end
endmodule
