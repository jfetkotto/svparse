// lrm: 6.11.1
// expect: pass
// A packed array, struct, union and enum are integral.
module m;
  typedef struct packed { logic [3:0] a; bit [3:0] b; } s_t;
  typedef enum logic [1:0] { A, B } e_t;
  typedef union packed { bit [7:0] x; s_t s; } u_t;
  logic [3:0][1:0] p;
  s_t s; e_t e; u_t u;
  initial begin
    p = 8'hFF; s = 8'hFF; e = A; u = 8'hFF;
    s = s + 1;
    p = p << 1;
  end
endmodule
