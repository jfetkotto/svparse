
function automatic int foo;
    automatic int arr[] = new[1000];
    return arr[0];
endfunction
module m;
    localparam int i = foo();
endmodule
