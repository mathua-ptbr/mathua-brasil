# Equação do replicador para jogos evolutivos

A equação do replicador descreve como as frequências das estratégias em uma população mudam quando os indivíduos se reproduzem a taxas determinadas pelos pagamentos dos encontros. É o análogo em tempo contínuo da seleção em uma população bem misturada. Para duas estratégias, a dinâmica se reduz a uma equação unidimensional cujos equilíbrios e estabilidade podem ser lidos diretamente de uma matriz de pagamentos.

## Hipóteses do modelo

Considere uma população infinita bem misturada com duas estratégias puras 1 e 2 e frequências $x$ e $1-x$. Os encontros entre indivíduos produzem pagamentos dados por uma matriz simétrica $2\times 2$ $A=\begin{pmatrix}a&b\\c&d\end{pmatrix}$, em que a entrada $a_{ij}$ é o pagamento da estratégia $i$ contra a estratégia $j$. Os pagamentos esperados são $f_1=ax+b(1-x)$ e $f_2=cx+d(1-x)$, e o pagamento médio é $\bar f=x f_1+(1-x)f_2$. A equação do replicador é $\dot x=x(f_1-\bar f)=x(1-x)(f_1-f_2)$. A replicação é assexuada, os pagamentos se traduzem diretamente em taxas de crescimento, o tamanho populacional é regulado implicitamente e os jogadores não mudam de estratégia durante a vida.

## Dedução

### Equação do replicador para duas estratégias

Com duas estratégias, a equação do replicador se simplifica porque $f_1-\bar f=(1-x)(f_1-f_2)$ e $f_2-\bar f=-x(f_1-f_2)$. Portanto, $\dot x=x(1-x)(f_1-f_2)$. Substituindo os pagamentos, obtém-se $f_1-f_2=(a-b-c+d)x+(b-d)$. Assim, $\dot x=x(1-x)[(a-b-c+d)x+(b-d)]$. Os pontos de equilíbrio ocorrem nas fronteiras $x=0$ e $x=1$ e em um ponto interior em que $f_1-f_2=0$. O sinal de $\dot x$ em cada intervalo determina se a estratégia 1 cresce ou decresce. Se $a-b-c+d>0$, a diferença de pagamentos aumenta com $x$, de modo que o replicador tem dependência de frequência positiva; se o coeficiente é negativo, ele tem dependência de frequência negativa.

## Equilíbrio misto interior

Faça $f_1-f_2=0$ com $0<x<1$. Isso dá $(a-b-c+d)x+(b-d)=0$ e, portanto, $x^*=\frac{d-b}{a-b-c+d}$, desde que o denominador seja diferente de zero. Um equilíbrio interior só tem significado biológico se $0<x^*<1$. A estabilidade a partir do fluxo unidimensional é determinada pelo sinal da derivada em $x^*$. Como $x^*(1-x^*)>0$, a derivada local de $\dot x$ em $x^*$ tem o mesmo sinal que $a-b-c+d$. Assim, $x^*$ é estável quando $a-b-c+d<0$ (dependência de frequência negativa ou anti-coordenação) e instável quando $a-b-c+d>0$ (dependência de frequência positiva ou coordenação). Se o denominador é zero e $b=d$, todo ponto é um equilíbrio; se o denominador é zero e $b\ne d$, não existe equilíbrio interior.

## Diferença de pagamentos e taxa de crescimento

O sucesso evolutivo da estratégia 1 é impulsionado pela diferença de pagamentos $\Delta f=f_1-f_2$. Seu valor na frequência $x$ é $\Delta f=(a-b-c+d)x+(b-d)$. Nas fronteiras $x=0$ e $x=1$, a taxa de crescimento do replicador se anula por causa do fator $x(1-x)$, mesmo que $\Delta f\ne0$; a estabilidade de uma fronteira é determinada por se um mutante raro tem crescimento positivo. Por exemplo, a estratégia 1 invade quando é rara se $\Delta f(0)=b-d>0$, isto é, $b>d$. A taxa de variação real é $\dot x=x(1-x)\Delta f$, e não $\Delta f$ isoladamente. Em um jogo de coordenação simétrico com $a>c$ e $d>b$, ambos os estados puros podem ser estáveis e o equilíbrio interior é instável, o que gera bistabilidade.

## Exemplo resolvido

Tome a matriz de pagamentos $\begin{pmatrix}1&4\\2&3\end{pmatrix}$ e a frequência atual $x=0,4$. Então $f_1=1\cdot 0,4+4\cdot 0,6=0,4+2,4=2,8$ e $f_2=2\cdot 0,4+3\cdot 0,6=0,8+1,8=2,6$, de modo que a diferença de pagamentos é $f_1-f_2=0,2$. A taxa de crescimento é $\dot x=x(1-x)(f_1-f_2)=0,4\cdot 0,6\cdot 0,2=0,048$. O equilíbrio interior resolve $a-b-c+d=1-4-2+3=-2$ e $d-b=3-4=-1$, logo $x^*=(-1)/(-2)=0,5$. Como $a-b-c+d=-2<0$, o equilíbrio interior é estável: para $x<0,5$ a diferença de pagamentos é positiva e $x$ aumenta, enquanto para $x>0,5$ ela diminui.

## Contraexemplo e limitações

A equação do replicador pressupõe uma população infinita bem misturada e pagamentos lineares nas frequências dos oponentes. Ela ignora a deriva em populações finitas, a estrutura espacial e os pagamentos não lineares ou dependentes da frequência provenientes de interações com múltiplos jogadores. Em uma população finita, um equilíbrio misto estável é apenas uma aproximação determinística; a deriva pode fixar uma das estratégias. Se a população não é bem misturada, a associação espacial pode favorecer a cooperação mesmo quando o replicador de campo médio prevê sua extinção. Por fim, a equação trata os pagamentos como diretamente proporcionais à taxa reprodutiva; se a relação entre pagamento e aptidão for não linear ou saturante, a dinâmica muda.

### Erro comum

Os estudantes frequentemente escrevem a equação do replicador como $\dot x=f_1-f_2$ e esquecem o fator $x(1-x)$, que é essencial para os equilíbrios de fronteira e para a estabilidade. Outro erro é formular o equilíbrio como $d-b$ em vez de $d-b$ dividido por $a-b-c+d$. Por fim, podem classificar mal a estabilidade verificando $f_1-f_2$ apenas nas fronteiras; o sinal de $a-b-c+d$ no equilíbrio interior determina a estabilidade.

## Conceitos relacionados

Esta aula se baseia em seleção natural e álgebra de matrizes. Ela conduz às estratégias evolutivamente estáveis, aos jogos falcão-pomba e à evolução social com múltiplos jogadores.
