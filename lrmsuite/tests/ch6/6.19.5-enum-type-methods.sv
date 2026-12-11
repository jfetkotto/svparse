// lrm: 6.19.5.7
// expect: pass
// An enum method can also be called on an enum member.
module m;
  typedef enum { A, B, C } e_t;
  e_t e;
  string s;
  initial begin
    s = A.name();
    e = B.next();
    e = e_t'(0);
  end
endmodule
