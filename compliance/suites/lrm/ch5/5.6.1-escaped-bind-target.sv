// lrm: 5.6.1 23.11
// expect: pass
// A bind target, module or instance path, is matched with either spelling.
module \target (input logic \a );
endmodule
module extra(input logic a);
endmodule
module \top ;
  logic x;
  target \t (.a(x));
endmodule
bind target extra e1(.a(a));
bind top.\t extra e2(.a(\a ));
