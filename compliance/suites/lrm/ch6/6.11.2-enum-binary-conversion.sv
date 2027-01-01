// lrm: 6.11.2 6.24.1
// expect: pass
module top;
  typedef enum bit [3:0] {A = 10, B = 9} E;
  typedef bit [3:0] bits_t;
  localparam bits_t P = (1'bx ? A : B) | bit'(1);
  if (P !== 4'b1001) $error("assignment");
  if (bits_t'((1'bx ? A : B) | bit'(1)) !== 4'b1001) $error("cast");
endmodule
