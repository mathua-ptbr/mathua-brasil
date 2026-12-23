# Regressão exponencial

A regressão exponencial ajusta um modelo da forma \(y = a b^{x}\) a dados que crescem ou decaem por um fator constante. Os dois parâmetros têm significados diretos: \(a\) é o valor em \(x = 0\), e \(b\) é o fator pelo qual o valor muda quando \(x\) aumenta em uma unidade.

## O fator de crescimento

Se o modelo é \(y = a b^{x}\), então valores consecutivos têm a razão \(y_{k+1}/y_k = b\). A razão é constante, e essa é a marca dos dados exponenciais.

Para os pontos \((0, 4)\), \((1, 8)\) e \((2, 16)\), as razões são \(8/4 = 2\) e \(16/8 = 2\). O fator de crescimento é 2. Uma razão maior que 1 significa crescimento, e uma razão entre 0 e 1 significa decaimento.

Tomar logaritmos transforma o modelo em uma reta: \(\ln y = \ln a + x \ln b\). Um ajuste linear sobre os valores logaritmizados recupera \(\ln b\) como o coeficiente angular, e a exponenciação fornece \(b\).

## O valor inicial

O parâmetro \(a\) é o valor do modelo em \(x = 0\), porque \(b^{0} = 1\). Se os dados incluírem um ponto em \(x = 0\), o valor inicial pode ser lido diretamente.

Quando a tabela começa em \(x = 1\), o valor em \(x = 0\) é recuperado dividindo pelo fator de crescimento. Um ponto \((1, 8)\) com fator de crescimento 2 implica \(a = 8/2 = 4\).

O valor inicial não é o mesmo que o primeiro número da tabela, a menos que esse número esteja em \(x = 0\). Verificar a entrada antes de nomear \(a\) evita esse erro.

## Previsão com o modelo ajustado

A previsão substitui uma nova entrada em \(y = a b^{x}\). Uma vez conhecidos \(a\) e \(b\), a aritmética é uma única potência e um único produto.

Para \(y = 3 \cdot 2^{x}\), a previsão em \(x = 5\) é \(3 \times 32 = 96\). O mesmo modelo fornece \(3 \times 2^{0} = 3\) no início, então o valor cresceu por um fator de 32 ao longo de cinco passos.

Previsões fora do intervalo dos dados são extrapolações. A aritmética ainda funciona, mas a afirmação de que o padrão continua é uma suposição sobre a situação, não um resultado da regressão.
