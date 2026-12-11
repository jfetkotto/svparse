// lrm: 3.11 3.12
// expect: pass
module leaf; endmodule
module mid; leaf l1 (); leaf l2 (); endmodule
module top; mid m1 (); mid m2 (); endmodule
