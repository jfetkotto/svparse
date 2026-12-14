
module m;
    class MyClass;
        logic x;
        function logic get(logic v);
            return v & x;
        endfunction
    endclass
    MyClass obj = new;
    logic a, result;
    always_comb begin
        result = obj.get(a);
    end
endmodule
