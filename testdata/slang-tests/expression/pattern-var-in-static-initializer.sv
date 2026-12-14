
module m;
    struct {int a; real b;} s;
    initial begin
        static int b = s matches '{a:.i, b:.j} ? i : 0;
    end
endmodule
