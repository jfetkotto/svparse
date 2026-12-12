typedef enum logic [1:0] { IDLE, RUN } state_t;
typedef struct packed { logic [3:0] hi, lo; } pair_t;
module top (input logic [7:0] a, input logic [3:0] n, input logic b, input state_t s, input pair_t p,
            output logic [8:0] o, output logic [7:0] q);
  assign o = a + n;                    // want
  assign o = a - b;                    // want
  assign q = s + 1;                    // want
  assign q = p + a;                    // want
  assign o = a * {n, n, b};            // want
  assign o = a + (n < 3);              // want
  assign o = a + (n << 1'b1);          // want: the shift is as wide as n
  localparam int W = 4; assign o = a + W;  // want: W is an int, not 8 bits
endmodule
