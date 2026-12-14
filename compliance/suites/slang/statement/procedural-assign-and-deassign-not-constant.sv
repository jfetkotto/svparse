
module m;
    function automatic int f1; static int x; assign x = 1; return x; endfunction
    function automatic int f2; static int x; deassign x; return 0; endfunction
    localparam int a = f1();
    localparam int b = f2();
endmodule
