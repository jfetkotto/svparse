// lrm: 7.2.2 10.9.2
// expect: pass
// A struct is assigned as a whole, by member, or from an assignment pattern.
module m;
  typedef struct { int a; byte b; } s_t;
  s_t x, y;
  initial begin
    x = '{1, 2};
    x = '{a: 3, b: 4};
    x = '{default: 0};
    x = '{int: 5, byte: 6};
    y = x;
    x.a = 7;
  end
endmodule
