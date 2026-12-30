# Critério algébrico de estabilidade de Routh-Hurwitz

O critério de Routh-Hurwitz determina quantas raízes de um polinômio real estão no semiplano direito sem resolver para as raízes. Ele constrói um arranjo triangular a partir dos coeficientes do polinômio e conta as trocas de sinal na primeira coluna. Para sistemas de ordem baixa, o critério se reduz a desigualdades simples, como a condição cúbica de que o produto dos dois coeficientes centrais deve exceder o termo constante.

## Definição

Para um polinômio real mônico $P(s)=s^n+a_{n-1}s^{n-1}+\cdots+a_0$, forme o arranjo de Routh. As duas primeiras linhas contêm os coeficientes em colunas alternadas: $[1,a_{n-2},a_{n-4},\dots]$ e $[a_{n-1},a_{n-3},a_{n-5},\dots]$. Cada entrada posterior é calculada por uma razão de determinantes a partir das duas linhas acima dela; por exemplo, a primeira entrada da terceira linha é $b_1=(a_{n-1}a_{n-2}-a_{n-3})/a_{n-1}$. Supondo que não haja pivôs nulos nem uma linha inteira de zeros, o número de trocas de sinal na primeira coluna é igual ao número de raízes no semiplano direito. O polinômio é Hurwitz estável, ou seja, todas as raízes têm parte real estritamente negativa, se e somente se todas as entradas da primeira coluna tiverem o mesmo sinal positivo.

## Condição de estabilidade cúbica e ganho crítico

Para o polinômio cúbico mônico $s^3+a_2s^2+a_1s+a_0$ com $a_2,a_1,a_0>0$, o arranjo de Routh tem entradas na primeira coluna iguais a 1, $a_2$ e $b_1=(a_2a_1-a_0)/a_2$. A estabilidade exige $b_1>0$, equivalentemente $a_2a_1>a_0$. Para a família $s^3+A s^2+B s+K$ com coeficientes constantes positivos $A,B$, o ganho crítico em que $b_1$ se anula é $K=AB$; nesse valor, um par de raízes está sobre o eixo imaginário e o sistema é marginalmente estável, e não estável.

## Construção do arranjo de Routh pela primeira coluna

A primeira entrada da terceira linha para um polinômio cúbico é $b_1=(a_2a_1-a_0)/a_2$. Se $a_2>0$, seu sinal é o sinal de $a_2a_1-a_0$; se essa diferença for negativa, a primeira coluna troca de sinal uma vez após $a_2$, indicando duas raízes no semiplano direito. Para ordens superiores, o mesmo padrão se repete: cada nova entrada da primeira coluna é um determinante das duas linhas anteriores dividido pelo pivô anterior. Um primeiro elemento nulo em uma linha exige a substituição por épsilon, e uma linha inteira de zeros exige o método do polinômio auxiliar.

## Margem de ganho para um laço de terceira ordem

Um laço com realimentação unitária com $G(s)=K/[s(s+a)(s+b)]$ para $a,b$ positivos tem polinômio característico $s^3+(a+b)s^2+ab s+K$. Aplicando a condição cúbica de Routh, obtém-se $K<a b(a+b)$. No ganho crítico $K_{\max}=ab(a+b)$, o laço tem um par de raízes sobre o eixo imaginário. A margem de ganho em termos absolutos é, portanto, $K_{\max}$, e substituir $a,b$ por constantes de tempo altera o limite numérico de acordo.

## Dedução

O arranjo de Routh é construído por eliminação euclidiana sobre as linhas de coeficientes pares e ímpares. A fórmula do determinante para cada nova entrada realiza um passo de divisão de polinômios, e a primeira coluna do arranjo resultante tem a mesma inércia, ou seja, a mesma contagem de zeros no semiplano direito, que o polinômio original. Para um polinômio cúbico, o arranjo tem três linhas: $[1,a_1]$, $[a_2,a_0]$ e $[b_1,0]$, com $b_1=(a_2a_1-a_0)/a_2$. A primeira coluna positiva exige $1>0$, $a_2>0$ e $b_1>0$, o que fornece a desigualdade enunciada. Resolver $b_1=0$ fornece o termo constante crítico para a família de ganhos.

## Exemplo resolvido

Para $s^3+5s^2+15s+K$, o ganho crítico é $K=5\times15=75$. Para $s^3+4s^2+9s+20$, a primeira entrada da linha de $s^1$ é $b_1=(4\times9-20)/4=16/4=4,00$. Para o laço com $G(s)=K/[s(s+2)(s+3)]$, o limite de estabilidade é $K_{\max}=2\times3\times(2+3)=30$, de modo que ganhos entre zero e trinta estabilizam o laço.

## Contraexemplo

Todos os coeficientes positivos são necessários para a estabilidade de um polinômio real, mas não suficientes. O polinômio cúbico $s^3+s^2+s+2$ tem coeficientes positivos 1,1,1,2, mas sua entrada de Routh é $b_1=(1\times1-2)/1=-1$. A primeira coluna $1,1,-1$ tem uma troca de sinal, então o polinômio tem um par de raízes no semiplano direito e é instável, apesar dos coeficientes positivos.

### Erro comum

O erro mais comum é supor que coeficientes positivos por si sós implicam estabilidade e pular a desigualdade do determinante. Outro erro é tratar a fronteira $b_1=0$ como estável; nesse ponto, as raízes estão sobre o eixo imaginário e o sistema oscila sem decaimento. Lembre-se também de normalizar o polinômio de modo que seu coeficiente líder seja positivo antes de ler os sinais, e de tratar pivôs nulos pelo método do épsilon em vez de dividir por zero.

## Conceitos relacionados

Esta aula se baseia em Realimentação de malha fechada, sensibilidade e rejeição de distúrbios e em Tipo de sistema e erros de rastreamento em regime permanente. Ela prepara Regras e assíntotas do lugar das raízes de Evans e Princípio do argumento e critério de estabilidade de Nyquist.
