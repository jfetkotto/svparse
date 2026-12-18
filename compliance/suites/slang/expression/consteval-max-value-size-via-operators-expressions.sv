
function automatic int f1;
    logic [31:0][999:0] arr1;
    logic [31:0][999:0] arr2;
    return int'({arr1, arr2});
endfunction

function automatic int f2;
    logic [31:0][499:0] arr1;
    return int'({8 {arr1}});
endfunction

module m;
    localparam int i = f1();
    localparam int j = f2();
endmodule
