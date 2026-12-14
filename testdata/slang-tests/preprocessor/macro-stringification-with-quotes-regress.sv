
`define FOO(x) if (!(x)) $error("asdf '%s'", `"x`")

module m;
    parameter foo = "bar";
    `FOO(foo == "bar");
endmodule
