
module m;
    real r[];
    initial begin
        void'(r.sum() with (item)); // iterExpr type (real) not integral
        void'(r.sum());             // element type (real) not integral
    end
endmodule
