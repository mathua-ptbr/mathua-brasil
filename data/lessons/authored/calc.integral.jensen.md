# Desigualdade de Jensen para integrais

## Convexidade e médias

A convexidade diz que o gráfico fica abaixo de suas cordas, de modo que o valor no ponto médio é no máximo a média dos valores nos extremos: \(f((a+b)/2) \le (f(a)+f(b))/2\). Para \(f(x) = x^2\) com extremos 0 e 2, o lado esquerdo é 1 e o lado direito é 2.

## A forma integral

A forma integral substitui o ponto médio pela média: \(f\left(\frac{1}{b-a}\int_a^b g\right) \le \frac{1}{b-a}\int_a^b f(g)\). No intervalo de 0 a 2 com \(g(x) = x\), a média é 1, então o lado esquerdo é 1 enquanto o lado direito é \(4/3 \approx 1,333\).

## A diferença para um quadrado

A diferença para um quadrado é a variância. No intervalo de 0 a 2, a média de \(x^2\) é \(4/3\) e o quadrado da média é 1, então a diferença é \(1/3\). Isso corresponde à variância uniforme \((b-a)^2/12 = 4/12 = 1/3\). A diferença se anula apenas quando a variável é constante.

Uma resposta completa nomeia a relação, substitui os dados e enuncia o resultado na linguagem do problema. Quando um segundo método estiver disponível, compare os dois resultados antes de prosseguir.
