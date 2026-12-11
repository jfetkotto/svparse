// lrm: 7.8.5
// expect: pass
// Any type with an equality operator can index an associative array, an
// unpacked struct included.
module m;
  typedef struct { byte B; int I; } rec_t;
  int a [rec_t];
  rec_t r;
  initial begin
    r.B = 1;
    a[r] = 5;
  end
endmodule
