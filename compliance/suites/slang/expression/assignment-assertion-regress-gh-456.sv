
module m;
    enum { A, B } foo;
    int bar;
    initial begin
        case (bar)
            A: begin end
            default;
        endcase
    end
endmodule
