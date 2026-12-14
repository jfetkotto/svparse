// lrm: 6.19.5.6 6.19.5
// expect: pass
// name() is the member's name, or "" for a value that is no member.
module m;
  typedef enum { A, B, C, D } e_t;
  localparam e_t E = B;
  if (E.name() != "B") $error("name");
  if (e_t'(7).name() != "") $error("name of a non-member");
endmodule
