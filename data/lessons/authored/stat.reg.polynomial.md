# Modelos de regressão polinomial

Uma regressão polinomial ajusta uma resposta como um polinômio em um preditor, adicionando potências desse preditor como termos separados para que a curva ajustada possa se encurvar.

## Curvatura no modelo

Uma reta supõe que a variação da resposta por unidade do preditor é constante. Um termo ao quadrado permite que essa variação mude por si mesma. Ajustar \(y = \beta_0 + \beta_1 x + \beta_2 x^2\) a pontos cuja subida desacelera com x dá um \(\beta_2\) negativo, de modo que a curva se achata. O modelo permanece linear nos coeficientes, então os mínimos quadrados se aplicam sem alteração.

## Coeficientes e preditores

As potências \(x\) e \(x^2\) são preditores separados cujos erros padrão dos coeficientes são correlacionados. Um teste t sobre \(\beta_2\) portanto responde se a curvatura é necessária, e não se x importa. Uma quadrática ajustada a 20 pontos com \(\beta_2 = -0{,}5\) e erro padrão 0{,}15 dá uma estatística t de aproximadamente menos 3,33. Centrar x subtraindo sua média geralmente reduz essa correlação.

## Interações

Um polinômio em uma variável e uma interação entre duas variáveis são recursos diferentes que costumam ser confundidos. O termo \(x_1 x_2\) diz que o efeito de um preditor depende do nível de outro, enquanto \(x^2\) diz que o efeito de um preditor depende do seu próprio nível. Um modelo com 3 preditores e todas as interações par a par tem 3 termos de interação, ao passo que um cúbico em um preditor tem 2 termos de potência.

A escolha entre os dois é uma afirmação sobre o mecanismo, então deve ser feita a partir do assunto antes de se inspecionar o ajuste.
