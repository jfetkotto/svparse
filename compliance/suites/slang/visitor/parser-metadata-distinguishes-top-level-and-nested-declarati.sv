
class RootClass;
    class NestedClass; endclass
endclass
interface RootInterface;
    class InterfaceClass; endclass
endinterface
package RootPackage;
    class PackagedClass; endclass
    checker PackagedChecker; endchecker
endpackage
checker RootChecker; endchecker
`default_nettype none
`timescale 1ns/1ps
module RootModule;
    module NestedModule; endmodule
    class ModuleClass; endclass
    checker ModuleChecker; endchecker
    if (1) begin : blockName
        class GeneratedClass; endclass
    end
endmodule
program RootProgram; endprogram
