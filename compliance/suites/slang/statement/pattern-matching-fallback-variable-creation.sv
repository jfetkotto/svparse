
module m;
    int bar;
    initial begin
        if (foo matches '{.a, tagged Jmp .b}) begin
            bar = a + b;
        end
    end
endmodule
