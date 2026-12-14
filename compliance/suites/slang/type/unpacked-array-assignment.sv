
 module test;
     localparam int a [1:0] = {1, 2};
     localparam int b [0:2] = a;
     int A[10:1];
     int C[24:1];
     assign A = C;
 endmodule
 