# Integrais de Riemann-Stieltjes

## Somas de Riemann-Stieltjes

Uma soma de Riemann-Stieltjes substitui a largura \(\Delta x\) por um incremento \(\Delta\alpha\), de modo que ela se escreve \(\sum f(t_i)(\alpha(x_i) - \alpha(x_{i-1}))\). Tomar \(\alpha(x) = x\) retorna a soma de Riemann comum. Tomar \(\alpha(x) = 2x\) dobra cada soma, então a integral também dobra.

## Integradores em degraus

Um integrador em degraus concentra toda a integral em seus saltos. Se \(\alpha\) salta em 2 em \(x = 1\) e em 3 em \(x = 2\), então a integral de \(f\) é \(2f(1) + 3f(2)\). Com \(f(x) = x^2\) o valor é \(2 \cdot 1 + 3 \cdot 4 = 14\).

## Somando os saltos

Somar os saltos de uma escada é o exemplo padrão. No intervalo de 0 a 3 com \(\alpha(x) = \lfloor x \rfloor\) os únicos saltos no interior são em 1 e 2, cada um de tamanho 1. Para \(f(x) = x\) a integral é \(f(1) + f(2) = 3\). Um salto em um extremo não contribui para o intervalo aberto.

Uma resposta completa nomeia a relação, substitui os dados e enuncia o resultado na linguagem do problema. Quando um segundo método estiver disponível, compare os dois resultados antes de prosseguir.
