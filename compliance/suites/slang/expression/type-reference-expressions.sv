
module m;
    bit [12:0] a, b;
    parameter type b_t = type(a);
    case (type(b_t))
        type(bit[12:0]): begin: b1 initial $display("asdf"); end
        type(real): begin: b2 initial $display("foo"); end
    endcase

    function int foo;
        case (type(b_t))
            type(bit[12:0]) : return 8;
            default         : return -1;
        endcase
    endfunction

    localparam int c = type(b_t) == type(bit[12:0]);
    localparam int d = type(b_t) !== type(bit[12:0]);
    localparam int e = foo();
endmodule
