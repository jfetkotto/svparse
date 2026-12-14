
function automatic int foo;
    int arr[1000];
    return arr[0];
endfunction
module m;
    localparam int i = foo();
endmodule
