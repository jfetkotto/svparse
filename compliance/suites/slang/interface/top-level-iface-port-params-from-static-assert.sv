
interface my_if #(parameter int MY_PARAM = 1);
    logic [MY_PARAM-1:0] data;
endinterface
module test_module #(parameter int REQUIRED = 2)(my_if my_if, output logic out);
    $static_assert(my_if.MY_PARAM == REQUIRED);
    assign out = my_if.data[1];
endmodule
