
module sub;
    parameter P = 0;
endmodule

module top;
    sub s();
    defparam s.P = 1;
    defparam s.P = 2;
endmodule
