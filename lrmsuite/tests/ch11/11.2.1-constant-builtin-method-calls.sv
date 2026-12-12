// lrm: 11.2.1
// expect: pass
// A built-in method that only reads its receiver is a constant expression
// when the receiver and arguments are constant; num, first and last do not
// read the value at all, so they are constant on a variable too.
module m;
  typedef enum { A, B, C } e_t;
  localparam string P = "Hello";
  localparam e_t E = B;
  e_t v;
  localparam int LEN = P.len();
  localparam string UP = P.toupper();
  localparam e_t NEXT = E.next();
  localparam int NUM = v.num();
  localparam e_t LAST = v.last();
  if (LEN != 5) $error("len is %0d", LEN);
  if (UP != "HELLO") $error("toupper is %s", UP);
  if (NEXT != C) $error("next is %s", NEXT.name());
  if (NUM != 3) $error("num is %0d", NUM);
  if (LAST != C) $error("last is %s", LAST.name());
endmodule
