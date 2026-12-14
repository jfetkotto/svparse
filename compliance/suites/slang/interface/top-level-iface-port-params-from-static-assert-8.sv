
interface my_if #(parameter int MY_PARAM = 1);
    logic [MY_PARAM-1:0] data;
endinterface
module other #(parameter int P = 2);
endmodule
module test_module(my_if my_if, output logic out);
    other o();
    $static_assert(my_if.MY_PARAM == o.P);
    assign out = my_if.data[1];
endmodule
