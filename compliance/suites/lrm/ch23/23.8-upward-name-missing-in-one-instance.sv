// lrm: 23.8 23.6
// expect: error
// kind: semantic
// error-line: 12
// The upward name cfg.s in user is searched for from each instance of user
// (LRM 23.8): under a it reaches an instance that declares s, under b one
// that does not, so the name cannot be resolved there.
module has; logic s; endmodule
module hasnt; endmodule
module sink (input logic x); endmodule
module user;
  sink k (.x(cfg.s));
endmodule
module a; has cfg (); user u (); endmodule
module b; hasnt cfg (); user u (); endmodule
module top; a x (); b y (); endmodule
