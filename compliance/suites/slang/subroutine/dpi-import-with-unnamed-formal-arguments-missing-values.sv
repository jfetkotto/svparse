
module m;
    import "DPI-C" function void f1(input int, output logic [3:0]);
    logic [3:0] r;
    initial begin
        f1(, r);
        f1(.x(1));
    end
endmodule
