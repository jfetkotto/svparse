
module m;
    function automatic string foo();
        string a = "a";
        string b = "b";
        a += b; // String concatentation using +=
        return a;
    endfunction
    localparam string ab1 = foo();

    // integer addition
    localparam int ab2 = int'("a" + "b");
    localparam int ab3 = int'("ab");

    // If a and b were concatenated, this would fire.
    $static_assert(ab2 != ab3);

    localparam string ab4 = "a" + "b";
    $static_assert(int'(ab4) == ab2);

    // Another non-standard concat, since one is not a string literal
    localparam string ab5 = "a" + ab4;

endmodule
