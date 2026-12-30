> Conteúdo obtido de [OpenStax Calculus Volume 1](https://openstax.org/books/calculus-volume-1/pages/1-introduction) por Gilbert Strang & Edwin "Jed" Herman, CC BY-NC-SA 4.0

## 2.2 O Limite de uma Função

### Objetivos de Aprendizagem

- 2.2.1 Usando a notação correta, descrever o limite de uma função.
- 2.2.2 Usar uma tabela de valores para estimar o limite de uma função ou para identificar quando o limite não existe.
- 2.2.3 Usar um gráfico para estimar o limite de uma função ou para identificar quando o limite não existe.
- 2.2.4 Definir limites laterais e fornecer exemplos.
- 2.2.5 Explicar a relação entre limites laterais e bilaterais.
- 2.2.6 Usando a notação correta, descrever um limite infinito.
- 2.2.7 Definir uma assíntota vertical.

O conceito de limite ou processo de limite, essencial para a compreensão do cálculo, existe há milhares de anos. De fato, os primeiros matemáticos usavam um processo de limite para obter aproximações cada vez melhores das áreas de círculos. No entanto, a definição formal de limite, como a conhecemos e entendemos hoje, só apareceu no final do século XIX. Começamos, portanto, nossa busca para compreender limites, como fizeram nossos ancestrais matemáticos, usando uma abordagem intuitiva. No final deste capítulo, munidos de uma compreensão conceitual de limites, examinamos a definição formal de um limite.

Começamos nossa exploração de limites observando os gráficos das funções

$$
f(x) = \frac{x^{2} - 4}{x - 2},\ g(x) = \frac{\left| {x - 2} \right|}{x - 2},\ \text{e}\ h(x) = \frac{1}{\left( {x - 2} \right)^{2}},
$$

que são mostrados na Figura 2.12. Em particular, vamos concentrar nossa atenção no comportamento de cada gráfico em e ao redor de $x = 2.$

![Estes gráficos mostram o comportamento de três funções diferentes ao redor de x = 2.](/diagrams/calculus/limit-behavior.svg)

*Figura 2.12 Estes gráficos mostram o comportamento de três funções diferentes ao redor de $x = 2.$*

Cada uma das três funções é indefinida em $x = 2,$ mas se fizermos essa afirmação e nenhuma outra, damos um quadro muito incompleto de como cada função se comporta nas proximidades de $x = 2.$ Para expressar o comportamento de cada gráfico nas proximidades de 2 de forma mais completa, precisamos introduzir o conceito de limite.

### Definição Intuitiva de um Limite

Vamos primeiro examinar mais de perto como a função $f(x) = {{(x^{2} - 4)}\text{/}{(x - 2)}}$ se comporta ao redor de $x = 2$ na Figura 2.12. À medida que os valores de *x* se aproximam de 2 por qualquer lado de 2, os valores de $y = f(x)$ se aproximam de 4. Matematicamente, dizemos que o limite de $f(x)$ quando *x* se aproxima de 2 é 4. Simbolicamente, expressamos esse limite como

$$
\underset{x\rightarrow 2}{\text{lim}}f(x) = 4.
$$

A partir dessa breve olhada informal em um limite, vamos começar a desenvolver uma definição intuitiva do limite. Podemos pensar no limite de uma função em um número *a* como sendo o único número real *L* do qual os valores funcionais se aproximam à medida que os valores de *x* se aproximam de *a,* desde que tal número real *L* exista. Dito com mais cuidado, temos a seguinte definição:

### Definição

Seja $f(x)$ uma função definida em todos os valores de um intervalo aberto contendo *a*, com a possível exceção do próprio *a*, e seja *L* um número real. Se *todos* os valores da função $f(x)$ se aproximam do número real *L* à medida que os valores de $x\left( {\neq a} \right)$ se aproximam do número *a*, então dizemos que o limite de $f(x)$ quando *x* se aproxima de *a* é *L*. (De forma mais sucinta, à medida que *x* se aproxima de *a*, $f(x)$ se aproxima e permanece próximo de *L*.) Simbolicamente, expressamos essa ideia como

$$
\underset{x\rightarrow a}{\text{lim}}f(x) = L.
$$

(2.3)

Podemos estimar limites construindo tabelas de valores funcionais e observando seus gráficos. Esse processo é descrito na seguinte Estratégia de Resolução de Problemas.

### Estratégia de Resolução de Problemas

#### Calculando um Limite Usando uma Tabela de Valores Funcionais

1.  Para calcular $\underset{x\rightarrow a}{\text{lim}}f(x),$ começamos completando uma tabela de valores funcionais. Devemos escolher dois conjuntos de valores de *x*, um conjunto de valores que se aproximam de *a* e são menores que *a*, e outro conjunto de valores que se aproximam de *a* e são maiores que *a*. A Tabela 2.1 demonstra como suas tabelas podem ser.  
    | *x* | $f(x)$ |  | *x* | $f(x)$ |
    |----|----|----|----|----|
    | $a - 0,1$ | $f\left( {a - 0,1} \right)$ |  | $a + 0,1$ | $f\left( {a + 0,1} \right)$ |
    | $a - 0,01$ | $f\left( {a - 0,01} \right)$ |  | $a + 0,01$ | $f\left( {a + 0,01} \right)$ |
    | $a - 0,001$ | $f\left( {a - 0,001} \right)$ |  | $a + 0,001$ | $f\left( {a + 0,001} \right)$ |
    | $a - 0,0001$ | $f\left( {a - 0,0001} \right)$ |  | $a + 0,0001$ | $f\left( {a + 0,0001} \right)$ |
    | Use valores adicionais conforme necessário. |  |  | Use valores adicionais conforme necessário. |  |

    Tabela 2.1 Tabela de Valores Funcionais para $\underset{x\rightarrow a}{\text{lim}}f(x)$
2.  Em seguida, vamos observar os valores em cada uma das colunas $f(x)$ e determinar se os valores parecem se aproximar de um único valor à medida que descemos cada coluna. Em nossas colunas, observamos a sequência $f\left( {a - 0,1} \right),f\left( {a - 0,01} \right),f\left( {a - 0,001} \right).,f\left( {a - 0,0001} \right),$ e assim por diante, e $f\left( {a + 0,1} \right),f\left( {a + 0,01} \right),f\left( {a + 0,001} \right),f\left( {a + 0,0001} \right),$ e assim por diante. (*Observação*: Embora tenhamos escolhido os valores de *x* $a \pm 0,1,a \pm 0,01,a \pm 0,001,a \pm 0,0001,$ e assim por diante, e esses valores provavelmente funcionarão quase sempre, em ocasiões muito raras podemos precisar modificar nossas escolhas.)
3.  Se ambas as colunas se aproximam de um valor comum de *y* *L*, declaramos $\underset{x\rightarrow a}{\text{lim}}f(x) = L.$ Podemos usar a seguinte estratégia para confirmar o resultado obtido da tabela ou como um método alternativo para estimar um limite.
4.  Usando uma calculadora gráfica ou software de computador que nos permita traçar funções, podemos plotar a função $f(x),$ garantindo que os valores funcionais de $f(x)$ para valores de *x* próximos de *a* estejam em nossa janela. Podemos usar o recurso de rastreamento para percorrer o gráfico da função e observar a leitura do valor de *y* à medida que os valores de *x* se aproximam de *a*. Se os valores de *y* se aproximam de *L* à medida que nossos valores de *x* se aproximam de *a* por ambas as direções, então $\underset{x\rightarrow a}{\text{lim}}f(x) = L.$ Podemos precisar ampliar nosso gráfico e repetir esse processo várias vezes.

Aplicamos essa Estratégia de Resolução de Problemas para calcular um limite no Exemplo 2.4.

### Exemplo 2.4

#### Calculando um Limite Usando uma Tabela de Valores Funcionais 1

Calcule $\underset{x\rightarrow 0}{\text{lim}}\frac{\text{sen} x}{x}$ usando uma tabela de valores funcionais.

#### Solução

Calculamos os valores de $f(x) = {{(\text{sen} x)}\text{/}x}$ para os valores de *x* listados na Tabela 2.2.

| *x* | $\frac{\text{sen} x}{x}$ |  | *x* | $\frac{\text{sen} x}{x}$ |
|----|----|----|----|----|
| −0,1 | 0,998334166468 |  | 0,1 | 0,998334166468 |
| −0,01 | 0,999983333417 |  | 0,01 | 0,999983333417 |
| −0,001 | 0,999999833333 |  | 0,001 | 0,999999833333 |
| −0,0001 | 0,999999998333 |  | 0,0001 | 0,999999998333 |

Tabela 2.2 Tabela de Valores Funcionais para $\underset{x\rightarrow 0}{\text{lim}}\frac{\text{sen} x}{x}$

*Observação*: Os valores nesta tabela foram obtidos usando uma calculadora e usando todas as casas fornecidas na saída da calculadora.

À medida que lemos cada coluna $\frac{\left( {\text{sen} x} \right)}{x}$, vemos que os valores em cada coluna parecem se aproximar de um. Assim, é bastante razoável concluir que $\underset{x\rightarrow 0}{\text{lim}}\frac{\text{sen} x}{x} = 1.$ Um gráfico gerado por calculadora ou computador de $f(x) = \frac{\left( {\text{sen} x} \right)}{x}$ seria semelhante ao mostrado na Figura 2.13, e confirma nossa estimativa.

![O gráfico de f(x) = (sen x)/x confirma a estimativa da Tabela 2.2.](/diagrams/calculus/sine-over-x.svg)

*Figura 2.13 O gráfico de $f(x) = {{(\text{sen} x)}\text{/}x}$ confirma a estimativa da Tabela 2.2.*

### Exemplo 2.5

#### Calculando um Limite Usando uma Tabela de Valores Funcionais 2

Calcule $\underset{x\rightarrow 4}{\text{lim}}\frac{\sqrt{x} - 2}{x - 4}$ usando uma tabela de valores funcionais.

#### Solução

Como antes, usamos uma tabela, neste caso, a Tabela 2.3, para listar os valores da função para os valores dados de *x*.

| *x* | $\frac{\sqrt{x} - 2}{x - 4}$ |  | *x* | $\frac{\sqrt{x} - 2}{x - 4}$ |
|----|----|----|----|----|
| 3,9 | 0,251582341869 |  | 4,1 | 0,248456731317 |
| 3,99 | 0,25015644562 |  | 4,01 | 0,24984394501 |
| 3,999 | 0,250015627 |  | 4,001 | 0,249984377 |
| 3,9999 | 0,250001563 |  | 4,0001 | 0,249998438 |
| 3,99999 | 0,25000016 |  | 4,00001 | 0,24999984 |

Tabela 2.3 Tabela de Valores Funcionais para $\underset{x\rightarrow 4}{\text{lim}}\frac{\sqrt{x} - 2}{x - 4}$

Após inspecionar esta tabela, vemos que os valores funcionais menores que 4 parecem estar diminuindo em direção a 0,25, enquanto os valores funcionais maiores que 4 parecem estar aumentando em direção a 0,25. Concluímos que $\underset{x\rightarrow 4}{\text{lim}}\frac{\sqrt{x} - 2}{x - 4} = 0,25.$ Confirmamos essa estimativa usando o gráfico de $f(x) = \frac{\sqrt{x} - 2}{x - 4}$ mostrado na Figura 2.14.

![O gráfico de f(x) = (sqrt(x) - 2)/(x - 4) confirma a estimativa da Tabela 2.3.](/diagrams/calculus/radical-over-x.svg)

*Figura 2.14 O gráfico de $f(x) = \frac{\sqrt{x} - 2}{x - 4}$ confirma a estimativa da Tabela 2.3.*

### Ponto de Verificação 2.4

Estime $\underset{x\rightarrow 1}{\text{lim}}\frac{\frac{1}{x} - 1}{x - 1}$ usando uma tabela de valores funcionais. Use um gráfico para confirmar sua estimativa.

Neste ponto, vemos pelos Exemplos 2.4 e 2.5 que pode ser igualmente fácil, se não mais fácil, estimar o limite de uma função inspecionando seu gráfico do que estimar o limite usando uma tabela de valores funcionais. No Exemplo 2.6, calculamos um limite exclusivamente observando um gráfico, em vez de usar uma tabela de valores funcionais.

### Exemplo 2.6

#### Calculando um Limite Usando um Gráfico

Para $g(x)$ mostrado na Figura 2.15, calcule $\underset{x\rightarrow-1}{\text{lim}}g(x).$

![O gráfico de g(x) inclui um valor que não está em uma curva suave.](/diagrams/calculus/one-value-off-the-curve.svg)

*Figura 2.15 O gráfico de $g(x)$ inclui um valor que não está em uma curva suave.*

#### Solução

Apesar do fato de que $g(-1) = 4,$ à medida que os valores de *x* se aproximam de −1 por qualquer lado, os valores de $g(x)$ se aproximam de 3. Portanto, $\underset{x\rightarrow-1}{\text{lim}}g(x) = 3.$ Observe que podemos determinar esse limite sem sequer conhecer a expressão algébrica da função.

Com base no Exemplo 2.6, fazemos a seguinte observação: É possível que o limite de uma função exista em um ponto, e que a função esteja definida nesse ponto, mas o limite da função e o valor da função no ponto podem ser diferentes.

### Ponto de Verificação 2.5

Use o gráfico de $h(x)$ na Figura 2.16 para calcular $\underset{x\rightarrow 2}{\text{lim}}h(x),$ se possível.

![Um gráfico da função h(x), que é uma parábola traçada em [-2,5, 5]. Há um círculo aberto onde o vértice deveria estar no ponto (2,-1).](/diagrams/calculus/missing-vertex.svg)

*Figura 2.16*

Observar uma tabela de valores funcionais ou observar o gráfico de uma função nos fornece uma visão útil sobre o valor do limite de uma função em um dado ponto. No entanto, essas técnicas dependem demais de suposições. Eventualmente, precisamos desenvolver métodos alternativos de calcular limites. Esses novos métodos são mais algébricos por natureza e os exploramos na próxima seção; no entanto, neste ponto introduzimos dois limites especiais que são fundamentais para as técnicas que virão.

### Teorema 2.1

#### Dois Limites Importantes

Seja *a* um número real e *c* uma constante.

1.  
    ``` math
    \underset{x\rightarrow a}{\text{lim}}x = a
    ```
    (2.4)
2.  
    ``` math
    \underset{x\rightarrow a}{\text{lim}}c = c
    ```
    (2.5)

Podemos fazer as seguintes observações sobre esses dois limites.

1.  Para o primeiro limite, observe que à medida que *x* se aproxima de *a*, $f(x)$ também se aproxima, porque $f(x) = x.$ Consequentemente, $\underset{x\rightarrow a}{\text{lim}}x = a.$
2.  Para o segundo limite, considere a Tabela 2.4.

| *x*            | $f(x) = c$ |     | *x*            | $f(x) = c$ |
|----------------|--------------|-----|----------------|--------------|
| $a - 0,1$    | *c*          |     | $a + 0,1$    | *c*          |
| $a - 0,01$   | *c*          |     | $a + 0,01$   | *c*          |
| $a - 0,001$  | *c*          |     | $a + 0,001$  | *c*          |
| $a - 0,0001$ | *c*          |     | $a + 0,0001$ | *c*          |

Tabela 2.4 Tabela de Valores Funcionais para $\underset{x\rightarrow a}{\text{lim}}c = c$

Observe que para todos os valores de *x* (independentemente de estarem se aproximando de *a*), os valores $f(x)$ permanecem constantes em *c*. Não temos escolha a não ser concluir $\underset{x\rightarrow a}{\text{lim}}c = c.$

### A Existência de um Limite

Ao considerarmos o limite no próximo exemplo, tenha em mente que, para o limite de uma função existir em um ponto, os valores funcionais devem se aproximar de um único valor real nesse ponto. Se os valores funcionais não se aproximam de um único valor, então o limite não existe.

### Exemplo 2.7

#### Calculando um Limite que Não Existe

Calcule $\underset{x\rightarrow 0}{\text{lim}}\text{sen}\left( {1\text{/}\textit{x}} \right)$ usando uma tabela de valores.

#### Solução

A Tabela 2.5 lista valores para a função $\text{sen}({1\text{/}{x)}}$ para os valores dados de *x*.

| *x* | $\text{sen}\left( \frac{1}{x} \right)$ |  | *x* | $\text{sen}\left( \frac{1}{x} \right)$ |
|----|----|----|----|----|
| −0,1 | 0,544021110889 |  | 0,1 | −0,544021110889 |
| −0,01 | 0,50636564111 |  | 0,01 | −0,50636564111 |
| −0,001 | −0,8268795405312 |  | 0,001 | 0,826879540532 |
| −0,0001 | 0,305614388888 |  | 0,0001 | −0,305614388888 |
| −0,00001 | −0,035748797987 |  | 0,00001 | 0,035748797987 |
| −0,000001 | 0,349993504187 |  | 0,000001 | −0,349993504187 |

Tabela 2.5 Tabela de Valores Funcionais para $\underset{x\rightarrow 0}{\text{lim}}\text{sen}\left( \frac{1}{x} \right)$

Após examinar a tabela de valores funcionais, podemos ver que os valores de *y* não parecem se aproximar de nenhum valor único. Parece que o limite não existe. Antes de tirar essa conclusão, vamos adotar uma abordagem mais sistemática. Tome a seguinte sequência de valores de *x* se aproximando de 0:

$$
\frac{2}{\pi},\frac{2}{3\pi},\frac{2}{5\pi},\frac{2}{7\pi},\frac{2}{9\pi},\frac{2}{11\pi}\text{,….}
$$

Os valores correspondentes de *y* são

$$
1,-1,1,-1,1,-1\text{,….}
$$

Neste ponto, podemos de fato concluir que $\underset{x\rightarrow 0}{\text{lim}}\text{sen}\left( {1\text{/}\textit{x}} \right)$ não existe. (Os matemáticos frequentemente abreviam "não existe" como DNE. Assim, escreveríamos $\underset{x\rightarrow 0}{\text{lim}}\text{sen}\left( {1\text{/}\textit{x}} \right)$ DNE.) O gráfico de $f(x) = \text{sen}\left( {1\text{/}x} \right)$ é mostrado na Figura 2.17 e dá uma imagem mais clara do comportamento de $\text{sen}({1\text{/}{x)}}$ à medida que *x* se aproxima de 0. Você pode ver que $\text{sen}({1\text{/}{\textit{x})}}$ oscila cada vez mais violentamente entre −1 e 1 à medida que *x* se aproxima de 0.

![O gráfico de f(x) = sen(1/x) oscila rapidamente entre −1 e 1 à medida que *x* se aproxima de 0.](/diagrams/calculus/oscillation.svg)

*Figura 2.17 O gráfico de $f(x) = \text{sen}({1\text{/}{x)}}$ oscila rapidamente entre −1 e 1 à medida que *x* se aproxima de 0.*

### Ponto de Verificação 2.6

Use uma tabela de valores funcionais para calcular $\underset{x\rightarrow 2}{\text{lim}}\frac{\left| {x^{2} - 4} \right|}{x - 2},$ se possível.

### Limites Laterais

Às vezes, indicar que o limite de uma função não existe em um ponto não nos fornece informações suficientes sobre o comportamento da função nesse ponto específico. Para ver isso, revisitamos agora a função $g(x) = {\left| {x - 2} \right|\text{/}\left( {x - 2} \right)}$ introduzida no início da seção (veja a Figura 2.12(b)). À medida que escolhemos valores de *x* próximos de 2, $g(x)$ não se aproxima de um único valor, então o limite quando *x* se aproxima de 2 não existe, ou seja, $\underset{x\rightarrow 2}{\text{lim}}g(x)$ DNE. No entanto, essa afirmação sozinha não nos dá um quadro completo do comportamento da função ao redor do valor de *x* 2. Para fornecer uma descrição mais precisa, introduzimos a ideia de limite lateral. Para todos os valores à esquerda de 2 (ou *o lado negativo de* 2), $g(x) = -1.$ Assim, à medida que *x* se aproxima de 2 pela esquerda, $g(x)$ se aproxima de −1. Matematicamente, dizemos que o limite quando *x* se aproxima de 2 pela esquerda é −1. Simbolicamente, expressamos essa ideia como

$$
\underset{x\rightarrow 2^{-}}{\text{lim}}g(x) = -1.
$$

Da mesma forma, à medida que *x* se aproxima de 2 pela direita (ou *pelo lado positivo*), $g(x)$ se aproxima de 1. Simbolicamente, expressamos essa ideia como

$$
\underset{x\rightarrow 2^{+}}{\text{lim}}g(x) = 1.
$$

Podemos agora apresentar uma definição informal de limites laterais.

### Definição

Definimos dois tipos de **limites laterais**.

*Limite pela esquerda:* Seja $f(x)$ uma função definida em todos os valores de um intervalo aberto da forma (*c*, *a*), e seja *L* um número real. Se os valores da função $f(x)$ se aproximam do número real *L* à medida que os valores de *x* (onde $x < \textit{a}\text{)}$ se aproximam do número *a*, então dizemos que *L* é o limite de $f(x)$ quando *x* se aproxima de a pela esquerda. Simbolicamente, expressamos essa ideia como

$$
\underset{x\rightarrow a^{-}}{\text{lim}}f(x) = L.
$$

(2.6)

*Limite pela direita:* Seja $f(x)$ uma função definida em todos os valores de um intervalo aberto da forma $\left( {a,c} \right),$ e seja *L* um número real. Se os valores da função $f(x)$ se aproximam do número real L à medida que os valores de *x* (onde $x > \textit{a}\text{)}$ se aproximam do número *a*, então dizemos que *L* é o limite de $f(x)$ quando *x* se aproxima de *a* pela direita. Simbolicamente, expressamos essa ideia como

$$
\underset{x\rightarrow a^{+}}{\text{lim}}f(x) = L.
$$

(2.7)

### Exemplo 2.8

#### Calculando Limites Laterais

Para a função \$f(x) = \begin{cases}
{x + 1} & {\text{se}\ x < 2} \\
{x^{2} - 4} & {\text{se}\ x \geq 2}
\end{cases},\$ calcule cada um dos seguintes limites.

1.  $\underset{x\rightarrow 2^{-}}{\text{lim}}f(x)$
2.  $\underset{x\rightarrow 2^{+}}{\text{lim}}f(x)$

#### Solução

Podemos usar tabelas de valores funcionais novamente, Tabela 2.6. Observe que para valores de *x* menores que 2, usamos $f(x) = x + 1$ e para valores de *x* maiores que 2, usamos $f(x) = x^{2} - 4.$

| *x*     | $f(x) = x + 1$ |     | *x*     | $f(x) = x^{2}-4$ |
|---------|------------------|-----|---------|--------------------|
| 1,9     | 2,9              |     | 2,1     | 0,41               |
| 1,99    | 2,99             |     | 2,01    | 0,0401             |
| 1,999   | 2,999            |     | 2,001   | 0,004001           |
| 1,9999  | 2,9999           |     | 2,0001  | 0,00040001         |
| 1,99999 | 2,99999          |     | 2,00001 | 0,0000400001       |

Tabela 2.6 Tabela de Valores Funcionais para \$f(x) = \left\{ \begin{array}{l}
{x + 1\ \text{se}\ x < 2} \\
{x^{2} - 4\ \text{se}\ x \geq 2}
\end{array} \right.\$

Com base nesta tabela, podemos concluir que a. $\underset{x\rightarrow 2^{-}}{\text{lim}}f(x) = 3$ e b. $\underset{x\rightarrow 2^{+}}{\text{lim}}f(x) = 0.$ Portanto, o limite (bilateral) de $f(x)$ não existe em $x = 2.$ A Figura 2.18 mostra um gráfico de $f(x)$ e reforça nossa conclusão sobre esses limites.

![O gráfico da função definida por partes dada. A primeira parte é f(x) = x+1 se x < 2. A segunda parte é x^2 – 4 se x >= 2. A primeira parte é uma reta com intercepto em x em (-1, 0) e intercepto em y em (0,1). Há um círculo aberto em (2,3), onde estaria o ponto final. A segunda parte é a metade direita de uma parábola voltada para cima. O vértice em (2,0) é um círculo sólido.](/diagrams/calculus/piecewise-jump.svg)

*Figura 2.18 O gráfico de $f(x) = \left\{ \begin{matrix} {x + 1\ \text{se}\ x < 2} \\ {x^{2} - 4\ \text{se}\ x \geq 2} \end{matrix} \right.$ tem uma quebra em $x = 2.$*

### Ponto de Verificação 2.7

Use uma tabela de valores funcionais para estimar os seguintes limites, se possível.

1.  $\underset{x\rightarrow 2^{-}}{\text{lim}}\frac{\left| {x^{2} - 4} \right|}{x - 2}$
2.  $\underset{x\rightarrow 2^{+}}{\text{lim}}\frac{\left| {x^{2} - 4} \right|}{x - 2}$

Vamos agora considerar a relação entre o limite de uma função em um ponto e os limites pela direita e pela esquerda nesse ponto. Parece claro que, se o limite pela direita e o limite pela esquerda têm um valor comum, então esse valor comum é o limite da função nesse ponto. Da mesma forma, se o limite pela esquerda e o limite pela direita assumem valores diferentes, o limite da função não existe. Essas conclusões estão resumidas em Relacionando Limites Laterais e Bilaterais.

### Teorema 2.2

#### Relacionando Limites Laterais e Bilaterais

Seja $f(x)$ uma função definida em todos os valores de um intervalo aberto contendo *a*, com a possível exceção do próprio *a*, e seja *L* um número real. Então,

$$
\underset{x\rightarrow a}{\text{lim}}f(x) = L\ \text{se e somente se}\ \underset{x\rightarrow a^{-}}{\text{lim}}f(x) = L\ \text{e}\ \underset{x\rightarrow a^{+}}{\text{lim}}f(x) = L.
$$

### Limites Infinitos

Calcular o limite de uma função em um ponto ou calcular o limite de uma função pela direita e pela esquerda em um ponto nos ajuda a caracterizar o comportamento de uma função ao redor de um dado valor. Como veremos, também podemos descrever o comportamento de funções que não têm limites finitos.

Voltamos agora nossa atenção para $h(x) = {1\text{/}{{(x - 2)}^{2},}}$ a terceira e última função introduzida no início desta seção (veja a Figura 2.12(c)). A partir de seu gráfico, vemos que à medida que os valores de *x* se aproximam de 2, os valores de $h(x) = {1\text{/}{(x - 2)}^{2}}$ se tornam cada vez maiores e, de fato, se tornam infinitos. Matematicamente, dizemos que o limite de $h(x)$ quando *x* se aproxima de 2 é mais infinito. Simbolicamente, expressamos essa ideia como

$$
\underset{x\rightarrow 2}{\text{lim}}h(x) = \text{+}\infty.
$$

De forma mais geral, definimos limites infinitos da seguinte forma:

### Definição

Definimos três tipos de **limites infinitos**.

*Limites infinitos pela esquerda:* Seja $f(x)$ uma função definida em todos os valores de um intervalo aberto da forma $\left( {b,a} \right).$

1.  Se os valores de $f(x)$ aumentam sem limite à medida que os valores de *x* (onde $x < \textit{a}\text{)}$ se aproximam do número *a*, então dizemos que o limite quando *x* se aproxima de *a* pela esquerda é mais infinito e escrevemos  
    ``` math
    \underset{x\rightarrow a^{-}}{\text{lim}}f(x) = \text{+}\infty.
    ```
    (2.8)
2.  Se os valores de $f(x)$ diminuem sem limite à medida que os valores de *x* (onde $x < \textit{a}\text{)}$ se aproximam do número *a*, então dizemos que o limite quando *x* se aproxima de *a* pela esquerda é menos infinito e escrevemos  
    ``` math
    \underset{x\rightarrow a^{-}}{\text{lim}}f(x) = \text{−}\infty.
    ```
    (2.9)

*Limites infinitos pela direita*: Seja $f(x)$ uma função definida em todos os valores de um intervalo aberto da forma $\left( {a,c} \right).$

1.  Se os valores de $f(x)$ aumentam sem limite à medida que os valores de *x* (onde $x > \textit{a}\text{)}$ se aproximam do número *a*, então dizemos que o limite quando *x* se aproxima de *a* pela direita é mais infinito e escrevemos  
    ``` math
    \underset{x\rightarrow a^{+}}{\text{lim}}f(x) = \text{+}\infty.
    ```
    (2.10)
2.  Se os valores de $f(x)$ diminuem sem limite à medida que os valores de *x* (onde $x > \textit{a}\text{)}$ se aproximam do número *a*, então dizemos que o limite quando *x* se aproxima de *a* pela direita é menos infinito e escrevemos  
    ``` math
    \underset{x\rightarrow a^{+}}{\text{lim}}f(x) = \text{−}\infty.
    ```
    (2.11)

*Limite infinito bilateral:* Seja $f(x)$ definida para todo $x \neq a$ em um intervalo aberto contendo *a*.

1.  Se os valores de $f(x)$ aumentam sem limite à medida que os valores de *x* (onde $x \neq \textit{a}\text{)}$ se aproximam do número *a*, então dizemos que o limite quando *x* se aproxima de *a* é mais infinito e escrevemos  
    ``` math
    \underset{x\rightarrow a}{\text{lim}}f(x) = \text{+}\infty.
    ```
    (2.12)
2.  Se os valores de $f(x)$ diminuem sem limite à medida que os valores de *x* (onde $x \neq \textit{a}\text{)}$ se aproximam do número *a*, então dizemos que o limite quando *x* se aproxima de *a* é menos infinito e escrevemos  
    ``` math
    \underset{x\rightarrow a}{\text{lim}}f(x) = \text{−}\infty.
    ```
    (2.13)

É importante entender que quando escrevemos afirmações como $\underset{x\rightarrow a}{\text{lim}}f(x) = \text{+}\infty$ ou $\underset{x\rightarrow a}{\text{lim}}f(x) = \text{-}\infty$ estamos descrevendo o comportamento da função, como acabamos de definir. Não estamos afirmando que um limite existe. Para que o limite de uma função $f(x)$ exista em *a*, ele deve se aproximar de um número real *L* à medida que *x* se aproxima de *a*. Dito isso, se, por exemplo, $\underset{x\rightarrow a}{\text{lim}}f(x) = \text{+}\infty,$ sempre escrevemos $\underset{x\rightarrow a}{\text{lim}}f(x) = \text{+}\infty$ em vez de $\underset{x\rightarrow a}{\text{lim}}f(x)$ DNE.

### Exemplo 2.9

#### Reconhecendo um Limite Infinito

Calcule cada um dos seguintes limites, se possível. Use uma tabela de valores funcionais e o gráfico $f(x) = {1\text{/}x}$ para confirmar sua conclusão.

1.  $\underset{x\rightarrow 0^{-}}{\text{lim}}\frac{1}{x}$
2.  $\underset{x\rightarrow 0^{+}}{\text{lim}}\frac{1}{x}$
3.  $\underset{x\rightarrow 0}{\text{lim}}\frac{1}{x}$

#### Solução

Comece construindo uma tabela de valores funcionais.

| *x*       | $\frac{1}{x}$ |     | *x*      | $\frac{1}{x}$ |
|-----------|-----------------|-----|----------|-----------------|
| −0,1      | −10             |     | 0,1      | 10              |
| −0,01     | −100            |     | 0,01     | 100             |
| −0,001    | −1000           |     | 0,001    | 1000            |
| −0,0001   | −10.000         |     | 0,0001   | 10.000          |
| −0,00001  | −100.000        |     | 0,00001  | 100.000         |
| −0,000001 | −1.000.000      |     | 0,000001 | 1.000.000       |

Tabela 2.7 Tabela de Valores Funcionais para $f(x) = \frac{1}{x}$

1.  Os valores de $1\text{/}x$ diminuem sem limite à medida que *x* se aproxima de 0 pela esquerda. Concluímos que  
    ``` math
    \underset{x\rightarrow 0^{-}}{\text{lim}}\frac{1}{x} = \text{−}\infty.
    ```
2.  Os valores de $1\text{/}x$ aumentam sem limite à medida que *x* se aproxima de 0 pela direita. Concluímos que  
    ``` math
    \underset{x\rightarrow 0^{+}}{\text{lim}}\frac{1}{x} = \text{+}\infty.
    ```
3.  Como $\underset{x\rightarrow 0^{-}}{\text{lim}}\frac{1}{x} = \text{-}\infty$ e $\underset{x\rightarrow 0^{+}}{\text{lim}}\frac{1}{x} = \text{+}\infty$ têm valores diferentes, concluímos que  
    ``` math
    \underset{x\rightarrow 0}{\text{lim}}\frac{1}{x}\ \text{DNE.}
    ```

O gráfico de $f(x) = {1\text{/}x}$ na Figura 2.19 confirma essas conclusões.

![O gráfico de f(x) = 1/x confirma que o limite quando *x* se aproxima de 0 não existe.](/diagrams/calculus/reciprocal.svg)

*Figura 2.19 O gráfico de $f(x) = {1\text{/}x}$ confirma que o limite quando *x* se aproxima de 0 não existe.*

### Ponto de Verificação 2.8

Calcule cada um dos seguintes limites, se possível. Use uma tabela de valores funcionais e o gráfico $f(x) = {1\text{/}x^{2}}$ para confirmar sua conclusão.

1.  $\underset{x\rightarrow 0^{-}}{\text{lim}}\frac{1}{x^{2}}$
2.  $\underset{x\rightarrow 0^{+}}{\text{lim}}\frac{1}{x^{2}}$
3.  $\underset{x\rightarrow 0}{\text{lim}}\frac{1}{x^{2}}$

É útil destacar que funções da forma $f(x) = {1\text{/}\left( {x - a} \right)^{n}},$ onde *n* é um inteiro positivo, têm limites infinitos à medida que *x* se aproxima de *a* pela esquerda ou pela direita (Figura 2.20). Esses limites estão resumidos em Limites Infinitos de Inteiros Positivos.

![A função f(x) = 1/(x - a)^n tem limites infinitos em *a*.](/diagrams/calculus/2.20.png)

*Figura 2.20 A função $f(x) = {1\text{/}\left( {x - a} \right)^{n}}$ tem limites infinitos em *a*.*

### Teorema 2.3

#### Limites Infinitos de Inteiros Positivos

Se *n* é um inteiro positivo par, então

$$
\underset{x\rightarrow a}{\text{lim}}\frac{1}{\left( {x - a} \right)^{n}} = \text{+}\infty.
$$

Se *n* é um inteiro positivo ímpar, então

$$
\underset{x\rightarrow a^{+}}{\text{lim}}\frac{1}{\left( {x - a} \right)^{n}} = \text{+}\infty
$$

e

$$
\underset{x\rightarrow a^{-}}{\text{lim}}\frac{1}{\left( {x - a} \right)^{n}} = \text{−}\infty.
$$

Também devemos destacar que nos gráficos de $f(x) = {1\text{/}{{(x - a)}^{n},}}$ os pontos no gráfico com coordenadas *x* muito próximas de *a* estão muito próximos da reta vertical $x = a.$ Ou seja, à medida que *x* se aproxima de *a*, os pontos no gráfico de $f(x)$ estão mais próximos da reta $x = a.$ A reta $x = a$ é chamada de assíntota vertical do gráfico. Definimos formalmente uma assíntota vertical da seguinte forma:

### Definição

Seja $f(x)$ uma função. Se qualquer uma das seguintes condições for válida, então a reta $x = a$ é uma **assíntota vertical** de $f(x).$

$$
\begin{array}{clc}
{\underset{x\rightarrow a^{-}}{\text{lim}}f(x)} & = & {\text{+}\infty\ \text{ou}\ \text{−∞}} \\
{\underset{x\rightarrow a^{+}}{\text{lim}}f(x)} & = & {\text{+}\infty\ \text{ou}\ \text{−∞}} \\
 & {\ \text{ou}} & \\
{\underset{x\rightarrow a}{\text{lim}}f(x)} & = & {\text{+}\infty\ \text{ou}\ \text{−∞}}
\end{array}
$$

### Exemplo 2.10

#### Encontrando uma Assíntota Vertical

Calcule cada um dos seguintes limites usando Limites Infinitos de Inteiros Positivos. Identifique quaisquer assíntotas verticais da função $f(x) = {1\text{/}\left( {x + 3} \right)^{4}}.$

1.  $\underset{x\rightarrow-3^{-}}{\text{lim}}\frac{1}{\left( {x + 3} \right)^{4}}$
2.  $\underset{x\rightarrow-3^{+}}{\text{lim}}\frac{1}{\left( {x + 3} \right)^{4}}$
3.  $\underset{x\rightarrow-3}{\text{lim}}\frac{1}{\left( {x + 3} \right)^{4}}$

#### Solução

Podemos usar Limites Infinitos de Inteiros Positivos diretamente.

1.  $\underset{x\rightarrow-3^{-}}{\text{lim}}\frac{1}{\left( {x + 3} \right)^{4}} = \text{+}\infty$
2.  $\underset{x\rightarrow-3^{+}}{\text{lim}}\frac{1}{\left( {x + 3} \right)^{4}} = \text{+}\infty$
3.  $\underset{x\rightarrow-3}{\text{lim}}\frac{1}{\left( {x + 3} \right)^{4}} = \text{+}\infty$

A função $f(x) = {1\text{/}\left( {x + 3} \right)^{4}}$ tem uma assíntota vertical em $x = -3.$

### Ponto de Verificação 2.9

Calcule cada um dos seguintes limites. Identifique quaisquer assíntotas verticais da função $f(x) = \frac{1}{\left( {x - 2} \right)^{3}}.$

1.  $\underset{x\rightarrow 2^{-}}{\text{lim}}\frac{1}{\left( {x - 2} \right)^{3}}$
2.  $\underset{x\rightarrow 2^{+}}{\text{lim}}\frac{1}{\left( {x - 2} \right)^{3}}$
3.  $\underset{x\rightarrow 2}{\text{lim}}\frac{1}{\left( {x - 2} \right)^{3}}$

No próximo exemplo, usamos nosso conhecimento de vários tipos de limites para analisar o comportamento de uma função em vários pontos diferentes.

### Exemplo 2.11

#### Comportamento de uma Função em Diferentes Pontos

Use o gráfico de $f(x)$ na Figura 2.21 para determinar cada um dos seguintes valores:

1.  $\underset{x\rightarrow-4^{-}}{\text{lim}}f(x);\underset{x\rightarrow-4^{+}}{\text{lim}}f(x);\underset{x\rightarrow-4}{\text{lim}}f(x);f(-4)$
2.  $\underset{x\rightarrow-2^{-}}{\text{lim}}f(x);\underset{x\rightarrow-2^{+}}{\text{lim}}f(x);\underset{x\rightarrow-2}{\text{lim}}f(x);f(-2)$
3.  $\underset{x\rightarrow 1^{-}}{\text{lim}}f(x);\underset{x\rightarrow 1^{+}}{\text{lim}}f(x);\underset{x\rightarrow 1}{\text{lim}}f(x);f(1)$
4.  $\underset{x\rightarrow 3^{-}}{\text{lim}}f(x);\underset{x\rightarrow 3^{+}}{\text{lim}}f(x);\underset{x\rightarrow 3}{\text{lim}}f(x);f(3)$

![O gráfico mostra f(x).](/diagrams/calculus/interrupted-curve.svg)

*Figura 2.21 O gráfico mostra $f(x).$*

#### Solução

Usando Limites Infinitos de Inteiros Positivos e o gráfico como referência, chegamos aos seguintes valores:

1.  $\underset{x\rightarrow-4^{-}}{\text{lim}}f(x) = 0;\underset{x\rightarrow-4^{+}}{\text{lim}}f(x) = 0;\underset{x\rightarrow-4}{\text{lim}}f(x) = 0;f(-4) = 0$
2.  $\underset{x\rightarrow-2^{-}}{\text{lim}}f(x) = 3.;\underset{x\rightarrow-2^{+}}{\text{lim}}f(x) = 3;\underset{x\rightarrow-2}{\text{lim}}f(x) = 3;f(-2)$ é indefinido
3.  $\underset{x\rightarrow 1^{-}}{\text{lim}}f(x) = 6;\underset{x\rightarrow 1^{+}}{\text{lim}}f(x) = 3;\underset{x\rightarrow 1}{\text{lim}}f(x)$ DNE; $f(1) = 6$
4.  $\underset{x\rightarrow 3^{-}}{\text{lim}}f(x) = \text{-}\infty;\underset{x\rightarrow 3^{+}}{\text{lim}}f(x) = \text{-}\infty;\underset{x\rightarrow 3}{\text{lim}}f(x) = \text{-}\infty;f(3)$ é indefinido

### Ponto de Verificação 2.10

Calcule $\underset{x\rightarrow 1}{\text{lim}}f(x)$ para $f(x)$ mostrado aqui:

### Exemplo 2.12

#### Abertura do Capítulo: A Equação de Einstein

![Uma imagem de uma nave espacial futurista viajando pelo espaço profundo.](/diagrams/calculus/2.22.png)

*Figura 2.22 (crédito: NASA)*

Na abertura do capítulo, mencionamos brevemente como Albert Einstein mostrou que existe um limite para a velocidade máxima que qualquer objeto pode atingir. Dada a equação de Einstein para a massa de um objeto em movimento, qual é o valor desse limite?

#### Solução

Nosso ponto de partida é a equação de Einstein para a massa de um objeto em movimento,

$$
m = \frac{m_{0}}{\sqrt{1 - \frac{v^{2}}{c^{2}}}},
$$

onde $m_{0}$ é a massa do objeto em repouso, *v* é sua velocidade, e *c* é a velocidade da luz. Para ver como a massa muda em altas velocidades, podemos traçar o gráfico da razão de massas $m\text{/}m_{0}$ em função da razão de velocidades, $v\text{/}c$ (Figura 2.23).

![Este gráfico mostra a razão de massas em função da razão de velocidades na equação de Einstein para a massa de um objeto em movimento.](/diagrams/calculus/mass-ratio.svg)

*Figura 2.23 Este gráfico mostra a razão de massas em função da razão de velocidades na equação de Einstein para a massa de um objeto em movimento.*

Podemos ver que à medida que a razão de velocidades se aproxima de 1, ou seja, à medida que a velocidade do objeto se aproxima da velocidade da luz, a razão de massas aumenta sem limite. Em outras palavras, a função tem uma assíntota vertical em ${v\text{/}c} = 1.$ Podemos testar alguns valores dessa razão para verificar essa ideia.

| $\frac{v}{c}$ | $\sqrt{1 - \frac{v^{2}}{c^{2}}}$ | $\frac{m}{m_{0}}$ |
|-----------------|------------------------------------|---------------------|
| 0,99            | 0,1411                             | 7,089               |
| 0,999           | 0,0447                             | 22,37               |
| 0,9999          | 0,0141                             | 70,71               |

Tabela 2.8 Razão de Massas e Velocidades para um Objeto em Movimento

Assim, de acordo com a Tabela 2.8, se um objeto com massa de 100 kg está viajando a 0,9999*c*, sua massa se torna 7071 kg. Como nenhum objeto pode ter massa infinita, concluímos que nenhum objeto pode viajar à velocidade da luz ou mais rápido que ela.
