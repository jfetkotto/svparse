/*
:name: unary_op_xnor_2
:description: ^~ operator test
:tags: 11.4.9
*/
module top();
int a = 12;
int b = 5;
initial begin
    a = ^~b;
end
endmodule