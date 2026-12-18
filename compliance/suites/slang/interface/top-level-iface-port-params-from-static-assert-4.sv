
package pkg;
    typedef logic [7:0] my_t;
endpackage
interface my_if #(parameter type DT = logic);
    DT data;
endinterface
module test_module(my_if my_if, output logic out);
    $static_assert(type(my_if.DT) == type(pkg::my_t));
    assign out = my_if.data[7];
endmodule
