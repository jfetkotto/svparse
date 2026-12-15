
module m #(parameter int i);
    wire a;
    foo f(.a({<< {a}}));
endmodule

module top; endmodule
