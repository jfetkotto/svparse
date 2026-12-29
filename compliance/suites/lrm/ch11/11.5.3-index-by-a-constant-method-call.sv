// lrm: 11.5.3 11.2.1 6.19.5 6.5
// expect: pass
// A method called on a constant is constant, and so is one whose value does not depend
// on that of the variable it is called on: each is part of the longest static prefix.
module top (input logic d);
  typedef enum { A, B, C, D } e_t;
  localparam e_t X = B;
  e_t x;
  logic [7:0] v;
  assign v[0] = d;
  assign v[3] = d;
  always_comb begin
    v[X.next()] = d;
    v[x.num()] = d;
  end
endmodule
