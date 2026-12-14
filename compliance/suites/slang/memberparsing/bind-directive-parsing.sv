
module m1 #(parameter int i)(input logic f);
endmodule;

bind targetScope.foo[3].bar m1 #(3) a(1);
bind other: b1, $root.b1[1] m1 #(4) b(0);
