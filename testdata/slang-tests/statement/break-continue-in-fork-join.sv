
module m;
    int bar;
    initial begin
        for (int i = 0; i < 10; i++) begin
            fork
                if (i == 0)
                    break;
                continue;
            join
        end
    end
endmodule
