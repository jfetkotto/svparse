
module m;
    int a, b;
    int foo[3];
    initial begin
        wait (1) begin : asdf
            automatic int i = 1;
            i++;
        end
        wait (foo) a += b;
    end
endmodule
