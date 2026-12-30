# Respostas funcionais de Holling dos tipos I, II e III

A taxa de alimentação de um predador depende da densidade de presas. Holling classificou três respostas fenomenológicas: um crescimento linear do Tipo I, uma curva saturante do Tipo II com tempo de manuseio e uma curva sigmoide do Tipo III causada por troca de presa ou aprendizado. Essas funções de resposta entram em modelos predador-presa e alteram se a predação é estabilizadora ou desestabilizadora.

## Hipóteses do modelo

Seja $R\ge 0$ a densidade de presas e $f(R)$ a taxa de alimentação por predador por unidade de tempo. O Tipo I é $f(R)=aR$, o Tipo II é $f(R)=aR/(1+ahR)$ com taxa de ataque $a>0$ e tempo de manuseio $h>0$, e o Tipo III é $f(R)=aR^2/(1+ahR^2)$. Os parâmetros são constantes, os predadores são idênticos e nenhuma interferência entre predadores é modelada.

## Resposta linear de Holling do Tipo I

Em uma resposta do Tipo I o predador busca a uma taxa constante e não gasta tempo manuseando presas, de modo que os encontros são proporcionais à densidade de presas: $f(R)=aR$. A função passa pela origem, tem coeficiente angular constante $a$ e cresce sem limite quando $R\to\infty$. Na prática, uma curva do Tipo I se aplica apenas em um intervalo limitado de densidade, até que a saciação ou o manuseio se torne limitante. Em um modelo predador-presa o termo linear é matematicamente conveniente porque as equações de Lotka-Volterra permanecem bilineares. Aumentar a taxa de ataque $a$ eleva o consumo proporcionalmente em toda densidade de presas.

## Dedução

### Resposta saturante de Holling do Tipo II

Um predador do Tipo II divide o tempo entre buscar e manusear presas. A taxa de encontro é $aR$, então a fração do tempo dedicada à busca é $1/(1+ahR)$ e a taxa de alimentação é $f(R)=\frac{aR}{1+ahR}$. Em baixa densidade de presas $f(R)\approx aR$; quando $R\to\infty$ a taxa se aproxima do teto $1/h$. A densidade de presas de meia saturação é $R_{1/2}=1/(ah)$, em que $f(R_{1/2})=1/(2h)$. A curva tem coeficiente angular positivo em toda parte, mas o coeficiente angular diminui, então a resposta é côncava. Em modelos predador-presa a saturação pode desestabilizar o equilíbrio ao enfraquecer o controle de cima para baixo em alta densidade de presas.

## Resposta sigmoide de Holling do Tipo III

Uma resposta do Tipo III é sigmoide: $f(R)=\frac{aR^2}{1+ahR^2}$. Perto de zero a taxa cresce quadraticamente, o que representa aprendizado ou troca para uma espécie de presa inicialmente rara. A densidade de meia saturação satisfaz $R^2=1/(ah)$, logo $R_{1/2}=1/\sqrt{ah}$, e o máximo é novamente $1/h$. Ocorre um ponto de inflexão onde a curva passa de convexa para côncava. Em um modelo predador-presa o achatamento em baixa densidade fornece refúgio para as presas em densidade muito baixa e pode estabilizar a coexistência ou produzir dois estados estáveis alternativos, dependendo dos parâmetros.

## Exemplo resolvido

Tome $a=2$ por predador por tempo e $h=0,5$ tempo por presa. Na densidade de presas $R=4$, o Tipo I dá $f=2\cdot 4=8$ presas por predador por tempo. O Tipo II dá $f=\frac{2\cdot 4}{1+2\cdot 0,5\cdot 4}=\frac{8}{5}=1,6$. O Tipo III dá $f=\frac{2\cdot 16}{1+2\cdot 0,5\cdot 16}=\frac{32}{17}\approx 1,88$. A meia saturação do Tipo II é $R_{1/2}=1/(2\cdot 0,5)=1$, enquanto o Tipo III tem $R_{1/2}=1/\sqrt{1}=1$. O máximo assintótico comum é $1/h=2$ presas por tempo.

## Contraexemplo e limitações

Uma resposta linear do Tipo I não pode permanecer válida em alta densidade de presas, pois uma taxa de alimentação sem limite viola os limites de digestão e manuseio. A fórmula do Tipo II com $h=0$ se reduz ao Tipo I, mas omitir o denominador quando $h>0$ superestima o consumo. Modelos do Tipo III às vezes são escritos com expoente $q>2$ como $aR^q/(1+ahR^q)$; usar $R^2$ quando os dados mostram um expoente diferente altera a meia saturação e o limiar de estabilidade. Por fim, nenhuma das três respostas inclui interferência entre predadores ou troca de defesa das presas, então elas são fenomenológicas.

### Erro comum

Os estudantes frequentemente confundem o tempo de manuseio $h$ com o inverso da taxa máxima e reportam $h$ em vez de $1/h$ como o teto. Também supõem que o Tipo II e o Tipo III têm a mesma meia saturação; o Tipo II dá $1/(ah)$, enquanto o Tipo III dá $1/\sqrt{ah}$. Outro erro é pensar que uma curva do Tipo III é sempre estabilizadora; dependendo dos parâmetros ela pode criar bistabilidade ou desestabilizar o equilíbrio de coexistência.

## Conceitos relacionados

Esta aula se baseia na dinâmica predador-presa de Lotka-Volterra. Ela leva ao modelo de Rosenzweig-MacArthur, ao paradoxo do enriquecimento e ao modelo da lagarta da broca do abeto.
