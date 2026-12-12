typedef struct packed { logic a; int b; } foo_t;
typedef struct packed { logic a; int b; } foo2_t;
typedef union packed { foo_t f; logic [32:0] v; } bar_t;
module top (input foo_t x, input logic [32:0] v, output foo_t y, output foo2_t z, output bar_t u);
  assign y = x;                        // the same type
  assign z = x;                        // the same members
  assign u = x;                        // a member of the union
  assign y = v;                        // a plain vector
endmodule
