// lrm: 6.7.1
// expect: pass
// A type parameter nothing can override is the type it is declared with.
module m;
  localparam type L = logic;
  wire L [1:0] a;
  wire L b;
  typedef struct packed { L x; } s_t;
  wire s_t c;
endmodule
module n #(parameter type T = logic);
  localparam type L = T;
  wire L [1:0] a;
  typedef enum T {A, B} e_t;
  wire e_t e;
endmodule
