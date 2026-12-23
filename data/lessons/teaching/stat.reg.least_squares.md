# A reta de regressão por mínimos quadrados

Uma reta de regressão prevê uma resposta $y$ a partir de uma variável explicativa $x$. A reta de mínimos quadrados é a reta que torna a soma dos quadrados dos resíduos verticais a menor possível.

## A reta de mínimos quadrados

Escreva a reta ajustada como

$$\hat{y} = b_0 + b_1 x.$$

O coeficiente angular é

$$b_1 = r\frac{s_y}{s_x},$$

e o coeficiente linear é

$$b_0 = \bar{y} - b_1\bar{x}.$$

A reta sempre passa pelo ponto $(\bar{x}, \bar{y})$. O coeficiente angular indica quantas unidades $\hat{y}$ varia quando $x$ aumenta em uma unidade.

## Coeficiente angular e coeficiente linear a partir dos dados

Suponha que uma reta passe por $(2, 5)$ e $(6, 13)$. O coeficiente angular é

$$b_1 = \frac{13-5}{6-2} = 2.$$

Usando o primeiro ponto, $5 = 2(2) + b_0$, logo $b_0 = 1$. A reta ajustada é $\hat{y} = 2x + 1$.

Com dados reais, os pontos raramente ficam exatamente sobre uma reta. As fórmulas de mínimos quadrados escolhem a reta que equilibra as distâncias verticais.

## Previsão e resíduos

Um resíduo é

$$e = y - \hat{y}.$$

É a distância vertical entre um valor observado e a previsão. Um resíduo positivo significa que a observação está acima da reta.

A previsão é mais segura dentro do intervalo dos valores observados de $x$. Extrapolar muito além desse intervalo supõe que o padrão de reta continue, o que os dados podem não sustentar.
