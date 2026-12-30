> Conteúdo adaptado de [Algebrica](https://algebrica.org/differential-of-a-function/), CC BY-NC 4.0

# Diferencial de uma função

Considere \(f(x)\) uma função [diferenciável](<../derivatives>) no intervalo \([a,b]\). Como a função é diferenciável, ela também é [contínua](<../continuous-functions/>) no intervalo dado. Consideremos dois pontos \(x\) e \(x + \Delta x \in [a,b]\).

Define-se o diferencial de uma função \(f(x)\), em relação ao ponto \(x\) e ao acréscimo \(\Delta x\), como o produto da derivada da função calculada em \(x\) pelo acréscimo \(\Delta x\):

\[\mathrm{d}y = f'(x) \cdot \Delta x \tag{1} \]

O diferencial da variável independente \(x\) é igual ao acréscimo da própria variável: \(\mathrm{d}x = \Delta x.\) Substituindo esse valor na definição, obtemos:

\[\mathrm{d}y = f'(x) \cdot \mathrm{d}x \tag{2} \]

Da fórmula, segue que a primeira derivada de uma função é a razão entre o diferencial da função e o da variável independente:

\[f'(x) = \frac{\mathrm{d}y}{\mathrm{d}x} \tag{3} \]

![](/diagrams/algebrica/differential.png)

Do ponto de vista geométrico, considere o triângulo ABC. Pelas propriedades da [trigonometria](<../tag/trigonometry/>) e dos triângulos retângulos, o lado \(\overline{BC}\) pode ser reescrito como:

\[\overline{BC} = \overline{AB} \cdot \tan(\alpha) \tag{4}\]

onde \(\overline{AB} = \Delta x\) e \(\tan(\alpha) = f'(x)\). A igualdade \((4)\) pode, portanto, ser reescrita como:

\[\begin{align} \overline{BC} &= \overline{AB} \cdot \tan(\alpha) \tag{5} \\\\[0.5em] &= \Delta x \cdot f'(x) \\\\[0.5em] &= \mathrm{d}y \end{align} \]

Em outras palavras, o diferencial \( dy \) é a variação da ordenada da reta tangente à curva ao passar do ponto A de abscissa \( x \) para o ponto B de abscissa \( x + \Delta x \).
