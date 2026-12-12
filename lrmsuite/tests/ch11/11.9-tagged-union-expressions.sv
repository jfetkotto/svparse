// lrm: 11.9 7.3.2
// expect: pass
module m;
  typedef union tagged { void Invalid; int Valid; } vi_t;
  vi_t v;
  int n;
  initial begin
    v = tagged Invalid;
    v = tagged Valid (5);
    v = tagged Valid 5;
    if (v matches tagged Valid .x) n = x;
    n = v.Valid;
  end
endmodule
