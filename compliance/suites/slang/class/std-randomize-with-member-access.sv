
module m;
    struct { int x; } s;
    struct { int arr[2]; } s2;

    function automatic void test;
        // Struct member access - non-standard but allowed
        void'(std::randomize(s.x));

        // Element select on struct member - non-standard but allowed
        void'(std::randomize(s2.arr[0]));
    endfunction
endmodule
