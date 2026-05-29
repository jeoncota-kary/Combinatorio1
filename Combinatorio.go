// Karen Villavicencio Cota
// 22760236
package main

import (
	"fmt"
)

// El producto representa un articulo del catalogo
type Producto struct {
	Nombre      string
	Precio      float64
	Categoria   string
	Descripcion string
}

var catalogo = []Producto{
	{Nombre: "Agua mineral", Precio: 20.00, Categoria: "Bebida", Descripcion: "Botella 600ml sin gas"},
	{Nombre: "Té verde", Precio: 30.00, Categoria: "Bebida", Descripcion: "Infusión caliente"},
	{Nombre: "Café Americano", Precio: 35.00, Categoria: "Bebida", Descripcion: "Café negro doble shot"},
	{Nombre: "Jugo de naranja", Precio: 45.00, Categoria: "Bebida", Descripcion: "Natural exprimido 355ml"},
	{Nombre: "Pastel de chocolate", Precio: 55.00, Categoria: "Postre", Descripcion: "Rebanada individual 120g"},
	{Nombre: "Burrito de res", Precio: 75.00, Categoria: "Comida", Descripcion: "Tortilla, carne, frijoles"},
	{Nombre: "Sandwich de pollo", Precio: 85.00, Categoria: "Comida", Descripcion: "Pan integral, pollo, verduras"},
	{Nombre: "Ensalada César", Precio: 95.00, Categoria: "Comida", Descripcion: "Lechuga romana, crutones"},
	{Nombre: "Pizza personal", Precio: 110.00, Categoria: "Comida", Descripcion: "4 rebanadas, queso y jitomate"},
	{Nombre: "Combo del día", Precio: 130.00, Categoria: "Combo", Descripcion: "Plato fuerte + bebida + postre"},
}

// Se encuentran todas las combinaciones validas
func encontrarCombinaciones(productos []Producto, presupuesto float64) [][]Producto {
	var resultado [][]Producto
	var backtrack func(int, []Producto, float64)
	backtrack = func(inicio int, actual []Producto, total float64) {

		//guardar combiinacion valida
		if len(actual) > 0 {
			copia := make([]Producto, len(actual))
			copy(copia, actual)
			resultado = append(resultado, copia)
		}
		//intentar agregar mas productos
		for i := inicio; i < len(productos); i++ {
			if total+productos[i].Precio <= presupuesto {
				actual = append(actual, productos[i])
				backtrack(i+1, actual, total+productos[i].Precio)
				actual = actual[:len(actual)-1]
			}
		}
	}
	backtrack(0, []Producto{}, 0)

	return resultado
}
func imprimirResultados(combis [][]Producto, presupuesto float64) {
	fmt.Printf("\nPresupuesto: $%.2f\n", presupuesto)
	fmt.Printf("Total de combinaciones: %d\n\n", len(combis))

	agrupadas := make(map[int]int)

	for _, c := range combis {
		agrupadas[len(c)]++
	}
	fmt.Println("Por cantidad de productos: ")

	for cantidad, total := range agrupadas {
		fmt.Printf("%d producto(s): %d combinacion(es)\n", cantidad, total)
	}
	var mejor []Producto
	mayorTotal := 0.0

	for i, combi := range combis {
		total := 0.0

		for _, p := range combi {
			total += p.Precio
		}
		if total > mayorTotal {
			mayorTotal = total
			mejor = combi
		}
		fmt.Printf("[%d] %d producto(s) - Total: $%.2f -Cambio: $%.2f\n", i+1, len(combi), total, presupuesto-total)

		for _, p := range combi {
			fmt.Printf("  %s $%.2f\n", p.Nombre, p.Precio)
		}
	}
	fmt.Printf("Mejor combinacion (mayor gasto):")

	for _, p := range mejor {
		fmt.Printf(" %s $%.2f\n", p.Nombre, p.Precio)
	}
	fmt.Printf("	Total: $%.2f\n", mayorTotal)
	fmt.Printf("	Cambio: $%.2f\n", presupuesto-mayorTotal)
}
func main() {
	var presupuesto float64

	fmt.Printf("Ingresa tu presupuesto: $")
	fmt.Scan(&presupuesto)

	combinaciones := encontrarCombinaciones(catalogo, presupuesto)
	imprimirResultados(combinaciones, presupuesto)
}
