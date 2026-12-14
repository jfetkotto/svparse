
package inner_pkg;
  typedef int some_t;
endpackage

package main_pkg;
  import inner_pkg::*;
  export inner_pkg::*;

  class Base #(type T);
    some_t t;
  endclass

  class Config extends Base #(virtual Ifc);
  endclass
endpackage

interface Ifc import main_pkg::*; #(parameter some_t p = 1);
  $static_assert($bits(Config) == 32);
endinterface
