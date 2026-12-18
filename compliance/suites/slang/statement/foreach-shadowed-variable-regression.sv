
class C #(parameter type foo_t);
    foo_t arr[];

    function void baz;
        foreach (arr[i]) begin
            for (int i = 0; i < 10; i++) begin
                if (i == 4)
                    break;
            end
        end
    endfunction
endclass

module m;
    C #(int) c;
endmodule
