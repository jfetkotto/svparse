
 module test;
     event a;
     localparam bits_a = $bits(a);
     event b [3:0];
     localparam bits_b = $bits(b);
     struct { event a; } c;
     localparam bits_c = $bits(c);
 endmodule
 