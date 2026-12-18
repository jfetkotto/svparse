// lrm: 23.5
// expect: pass
// With a non-ANSI extern declaration, (.*) takes its port list and the body
// declares the directions, as in the clause's example.
extern module m (a, b);
module m (.*); input a; output b; endmodule
