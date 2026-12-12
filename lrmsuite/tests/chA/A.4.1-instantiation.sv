// lrm: A.4.1
// expect: pass
// An instantiation names a module, interface, program or checker and lists
// its instances.
module sub #(parameter int P = 1) (input a, output b); endmodule
module top; logic a; wire b; sub u (a, b); endmodule
