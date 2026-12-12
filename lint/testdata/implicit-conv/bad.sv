typedef struct packed { logic a; int b; } foo_t;
typedef union packed { int a; int b; } bar_t;
typedef enum logic [1:0] { A, B } ab_t;
typedef enum logic [1:0] { C, D } cd_t;
module top (input bar_t bar, input ab_t e, output foo_t foo, output foo_t g);
  always_comb foo = bar;               // want
  assign g = e;                        // want
endmodule
