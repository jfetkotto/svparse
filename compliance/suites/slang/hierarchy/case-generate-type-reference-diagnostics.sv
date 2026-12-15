
module m #(parameter type T = int);
    case (type(T)) type(int): begin : a end type(int): begin : b end endcase
    case (type(T)) type(real): begin : c end endcase
endmodule
