
module m;
    logic ext_sig;
    class MyClass;
        static function logic compute(logic v);
            return v & ext_sig;
        endfunction
    endclass
    logic a, result;
    always_comb begin
        result = MyClass::compute(a);
    end
endmodule
