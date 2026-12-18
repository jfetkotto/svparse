// lrm: 7.3.2
// expect: pass
module m;
  typedef union tagged packed { void Invalid; int Valid; } vint_t;
  vint_t v;
  initial begin
    v = tagged Invalid;
    v = tagged Valid (5);
    $display($bits(vint_t));
  end
endmodule
