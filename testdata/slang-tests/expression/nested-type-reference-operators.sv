
module m;
    int i;
    localparam int a = type(type(int)) == type(int);
    localparam int b = type(type(i)) == type(int);
    localparam int c = type(type(type(i))) != type(int);
    localparam int d = $bits(type(type(i)));

    case (type(type(i)))
        type(int): begin: b1 end
    endcase
endmodule
