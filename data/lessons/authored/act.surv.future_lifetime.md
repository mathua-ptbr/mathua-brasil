# Variável aleatória de tempo de vida futuro e probabilidades de sobrevivência

A análise atuarial de sobrevivência modela o tempo de vida restante de um segurado como uma variável aleatória não negativa, em vez de um cronograma determinístico. Condicionado a um indivíduo com idade $x$, o tempo de vida futuro $T_x$ registra o número de anos adicionais vividos, e sua distribuição determina toda probabilidade de sobrevivência, expectativa de vida e benefício contingente à vida usados posteriormente no domínio. Escrever as probabilidades de sobrevivência em termos de uma única função de sobrevivência mantém as definições consistentes entre idades e torna a álgebra da probabilidade condicional transparente.

## Função de sobrevivência e probabilidade de sobrevivência por t anos

Seja $S(y)=\Pr(T_0>y)$ a função de sobrevivência para um recém-nascido, com $S(0)=1$ e $S(y)$ não crescente e contínua à direita. Um indivíduo observado vivo com idade $x$ tem distribuição do tempo de vida futuro $\Pr(T_x>t)=\Pr(T_0>x+t \mid T_0>x)=S(x+t)/S(x)$, desde que $S(x)>0$. O símbolo atuarial ${}_t p_x$ denota essa probabilidade de sobrevivência condicional e ${}_t q_x=1-{}_t p_x$ denota a probabilidade condicional de morrer dentro de $t$ anos. Sob a lei de De Moivre $S(y)=(\omega-y)/\omega$ em $0\le y<\omega$, a probabilidade condicional simplifica-se para $(\omega-x-t)/(\omega-x)$ sempre que $0\le t<\omega-x$. A função de sobrevivência geral também satisfaz a regra de multiplicação ${}_{t+u}p_x={}_t p_x\,{}_u p_{x+t}$.

## Sobrevivência diferida e probabilidade de falha

O evento de um indivíduo sobreviver $t$ anos e morrer nos $u$ anos seguintes tem probabilidade ${}_{t|u}q_x=\Pr(t<T_x\le t+u)={}_t p_x-{}_{t+u}p_x={}_t p_x\,{}_u q_{x+t}$. Essa probabilidade diferida é a diferença de duas probabilidades de sobrevivência na mesma idade inicial, portanto está sempre entre zero e um e tende a zero quando $u\to0$. Com uma função de sobrevivência de potência $S(y)=((\omega-y)/\omega)^\alpha$ em $0\le y<\omega$, a sobrevivência condicional até $t$ anos é $((\omega-x-t)/(\omega-x))^\alpha$, e a probabilidade diferida é a diferença dessa expressão em $t$ e em $t+u$. O expoente $\alpha$ controla a forma da taxa de risco: valores maiores de $\alpha$ deslocam mais mortes em direção à idade limite sem alterar a fronteira do suporte $\omega$.

## Expectativa de vida completa e momentos de sobrevivência

A expectativa completa do tempo de vida futuro na idade $x$ é a área sob a curva de sobrevivência condicional, $e_x=\mathrm{E}[T_x]=\int_0^{\omega-x}{}_t p_x\,dt$. Para o modelo de sobrevivência de potência com $\alpha\ge1$ inteiro, substituindo $u=(\omega-x-t)/(\omega-x)$ obtém-se $\int_0^{\omega-x}(1-t/(\omega-x))^\alpha\,dt=(\omega-x)/(\alpha+1)$. O resultado reduz-se à conhecida média de De Moivre $(\omega-x)/2$ quando $\alpha=1$ e diminui à medida que $\alpha$ aumenta, porque a mortalidade concentra-se em idades mais avançadas. Momentos de ordem superior de $T_x$ decorrem de $\mathrm{E}[T_x^m]=m\int_0^{\omega-x}t^{m-1}{}_t p_x\,dt$ para $m\ge1$ inteiro, de modo que a mesma curva de sobrevivência fornece variâncias e momentos de cauda sem fórmulas separadas.

## Definição e notação

Para um indivíduo com idade $x$ e função de sobrevivência $S$ satisfazendo $S(x)>0$, defina $T_x$ por $\Pr(T_x>t)=S(x+t)/S(x)$ para $t\ge0$. Então ${}_t p_x=\Pr(T_x>t)$, ${}_t q_x=1-{}_t p_x$, ${}_{t|u}q_x=\Pr(t<T_x\le t+u)$, e a expectativa completa é $e_x=\int_0^\infty {}_t p_x\,dt$. A função de sobrevivência é não crescente, contínua à direita, tende a zero quando $y\to\infty$ (ou em uma idade limite finita $\omega$), e tem $S(0)=1$ quando a mortalidade começa no nascimento; restringir a um indivíduo com idade $x$ exige $S(x)>0$.

## Hipóteses e escopo

- A função de sobrevivência é não crescente, contínua à direita e satisfaz $0\le S(y)\le1$ com $S(0)=1$ e $\lim_{y\to\infty}S(y)=0$.
- As probabilidades condicionais dividem por $S(x)$ apenas quando $S(x)>0$, portanto a idade $x$ deve estar abaixo do ponto extremo do suporte onde a sobrevivência é positiva.
- Os exemplos de De Moivre e de sobrevivência de potência assumem uma idade limite finita $\omega$ e sobrevivência exata até idades abaixo de $\omega$.
- A independência entre indivíduos distintos não é assumida aqui; essas fórmulas descrevem um único indivíduo, e extensões para vidas conjuntas exigem uma especificação separada de sobrevivência conjunta.

## Dedução

Pela definição de probabilidade condicional, $\Pr(T_x>t)=\Pr(T_0>x+t\mid T_0>x)=S(x+t)/S(x)$ sempre que $S(x)>0$. Subtraindo isso de um obtém-se ${}_t q_x=(S(x)-S(x+t))/S(x)$, e tomando a diferença em $t+u$ e $t$ obtém-se ${}_{t|u}q_x=(S(x+t)-S(x+t+u))/S(x)$. Integrando a probabilidade de sobrevivência por partes e usando $T_x\ge0$ obtém-se $\mathrm{E}[T_x]=\int_0^\infty\Pr(T_x>t)\,dt=\int_0^\infty {}_t p_x\,dt$. Para o modelo de potência, substitua $u=(\omega-x-t)/(\omega-x)$ de modo que $dt=-(\omega-x)du$ e a integral torna-se $(\omega-x)\int_0^1 u^\alpha\,du=(\omega-x)/(\alpha+1)$.

## Exemplo resolvido

Considere a lei de De Moivre com idade limite $\omega=100$ e um indivíduo com idade $x=40$, de modo que $S(y)=1-y/100$. A probabilidade de sobrevivência condicional por 25 anos é ${}_{25}p_{40}=S(65)/S(40)=0.35/0.60=0.583333$. A probabilidade de sobreviver 10 anos e morrer nos 15 anos seguintes é ${}_{10|15}q_{40}={}_{10}p_{40}-{}_{25}p_{40}=S(50)/S(40)-S(65)/S(40)=(0.50-0.35)/0.60=0.25$. A expectativa completa é $e_{40}=(100-40)/2=30$ anos. Como verificação, a probabilidade diferida mais $\Pr(T_{40}\le10)$ mais a sobrevivência além de 25 anos é $0.25+0.166667+0.583333=1$.

## Contraexemplo

Considere uma função de sobrevivência que apresenta um salto para baixo ou não é contínua à direita, como $S(y)=0.5$ para $0\le y<70$ e $S(y)=0$ para $y\ge70$. Na idade $x=70$ o denominador $S(x)$ é zero, então ${}_t p_{70}=S(70+t)/S(70)$ é indefinido, embora a fórmula pareça inofensiva. Isso mostra por que a condição $S(x)>0$ não pode ser descartada. Uma segunda manipulação inválida é supor que ${}_t p_x$ é decrescente em $t$ mantendo a idade fixa se a função de sobrevivência não for monótona; uma função definida por partes que cresce entre idades viola a propriedade que define uma função de sobrevivência e quebra a identidade de subtração para probabilidades diferidas.

## Erro comum

Um erro comum é escrever ${}_t q_x=1-S(x+t)$ em vez de $1-S(x+t)/S(x)$, esquecendo de condicionar à sobrevivência até a idade $x$. Com $S(40)=0.60$ e $S(65)=0.35$, a expressão incorreta fornece 0.65, enquanto a probabilidade condicional correta é 0.583333. Outro erro frequente é tratar $T_x$ como sem memória em $x$ sem verificar se a lei de sobrevivência realmente tem força constante; uma força decrescente, como a mortalidade de Gompertz, torna sobreviver da idade 40 aos 50 bastante diferente de sobreviver da idade 80 aos 90.

## Conceitos relacionados

Esta aula baseia-se em Funções de sobrevivência e Probabilidade condicional de um evento. Ela fornece a base para Força de mortalidade e integração do risco e Tempo de vida futuro discreto e expectativa de vida.
