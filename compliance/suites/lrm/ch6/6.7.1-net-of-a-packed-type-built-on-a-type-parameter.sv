// lrm: 6.7.1
// expect: pass
module m #(parameter type T = logic);
  wire T [1:0] w;
  typedef struct packed { T a; } p_t;
  wire p_t x;
  typedef T [3:0] v_t;
  wire v_t [1:0] y;
  typedef struct packed { T a; bit b; } mix_t;
  wire mix_t z;
endmodule
