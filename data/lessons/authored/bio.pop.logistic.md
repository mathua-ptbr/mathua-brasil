# Crescimento logístico e capacidade de suporte

Os recursos não podem sustentar um crescimento exponencial indefinido. A equação logística acrescenta uma penalidade dependente da densidade, proporcional ao tamanho da população, de modo que o crescimento desacelere à medida que a população se aproxima de uma capacidade de suporte. O modelo produz uma curva sigmoide e introduz a capacidade de suporte como um equilíbrio atrator para populações iniciais positivas.

## Hipóteses do modelo

O modelo logístico supõe uma população fechada com taxa de crescimento per capita $r(N)=r(1-N/K)$, em que a taxa intrínseca $r>0$ e a capacidade de suporte $K>0$ são constantes. O estado $N(t)$ é não negativo e o tempo é contínuo. A taxa per capita decresce linearmente com a densidade, torna-se zero em $N=K$ e é negativa acima de $K$. Não se incluem atraso temporal, efeito Allee nem estocasticidade.

## Equação logística e capacidade de suporte

A equação é $\frac{dN}{dt}=rN\left(1-\frac{N}{K}\right)$. Seus equilíbrios resolvem $rN(1-N/K)=0$, dando $N=0$ e $N=K$. Para $0<N<K$ a derivada é positiva; para $N>K$ ela é negativa. Linearizando $f(N)=rN(1-N/K)$ obtém-se $f'(N)=r(1-2N/K)$. Em $N=0$ o autovalor é $r>0$, logo a extinção é instável. Em $N=K$ o autovalor é $-r<0$, logo a capacidade de suporte é localmente assintoticamente estável. A taxa de crescimento per capita $r(1-N/K)$ é máxima em baixa densidade e decresce até zero em $K$.

## Solução logística em forma fechada

Separe as variáveis em $\frac{dN}{N(1-N/K)}=r\,dt$ e use frações parciais $\frac{K}{N(K-N)}=\frac{1}{N}+\frac{1}{K-N}$. A integração dá $\ln\frac{N}{K-N}=rt+C$. Impondo $N(0)=N_0$ com $0<N_0<K$ obtém-se $N(t)=\frac{K}{1+A e^{-rt}}$, em que $A=\frac{K-N_0}{N_0}>0$. Quando $t\to\infty$, o termo $A e^{-rt}\to 0$ e $N(t)\to K$. O ponto de inflexão ocorre em $N=K/2$, onde o crescimento absoluto $dN/dt$ é maximizado em $rK/4$.

## Dedução

### Tempo até uma fração alvo e dependência da densidade

Para encontrar quando $N$ atinge uma fração $f$ da capacidade de suporte, resolva $f=\frac{1}{1+A e^{-rt}}$. O rearranjo dá $e^{rt}=A\frac{f}{1-f}$ e, portanto, $t=\frac{1}{r}\ln\left(\frac{K-N_0}{N_0}\frac{f}{1-f}\right)$. A expressão exige $N_0 < fK$, caso contrário a população já está acima do alvo e não existe solução positiva. A taxa de crescimento instantânea na densidade $N$ é $rN(1-N/K)$, que se anula em $K$ e é negativa acima de $K$. A dependência da densidade é a fonte da autorregulação e da sensibilidade do tempo de recuperação a $r$.

## Exemplo resolvido

Sejam $K=1000$, $N_0=100$ e $r=0.5$ por dia. Então $A=(1000-100)/100=9$ e $N(t)=1000/(1+9e^{-0.5t})$. Após 4 dias, $N(4)=1000/(1+9e^{-2})\approx 1000/(1+1.218)=450.8$. Para atingir 75 por cento da capacidade de suporte, $t=\frac{1}{0.5}\ln\left(9\cdot \frac{0.75}{0.25}\right)=2\ln 27\approx 6.59$ dias. Em $N=500$ a taxa de crescimento é $0.5\cdot 500\cdot 0.5=125$ indivíduos por dia, que é igual a $rK/4=125$.

## Contraexemplo e limitações

O modelo logístico prevê recuperação a partir de qualquer população inicial positiva, portanto não consegue descrever um efeito Allee forte, em que populações pequenas decrescem até a extinção. Ele também supõe que $r$ e $K$ permaneçam constantes e que a dependência da densidade atue sem atraso; a dependência da densidade com atraso pode gerar ciclos ou caos. Usar $N(t)=K/(1+A e^{-rt})$ com $N_0>K$ é inválido porque $A$ se torna negativo e a expressão tem uma singularidade em tempo finito se for estendida sem cuidado. Para $N_0>K$ a mesma forma algébrica ainda funciona com $A=(K-N_0)/N_0\in(-1,0)$ e a solução decresce monotonicamente em direção a $K$ sem qualquer singularidade em tempo finito.

### Erro comum

Os estudantes frequentemente pensam que a taxa de crescimento logístico $dN/dt$ é maximizada em $N=K/2$ independentemente da condição inicial; isso é verdade para a curva logística simétrica, mas a colheita máxima sustentável por unidade de tempo é $rK/4$ apenas quando a colheita mantém o estoque próximo de $K/2$. Outro erro é interpretar $K$ como um teto que interrompe instantaneamente o crescimento, em vez de um equilíbrio atrator abordado assintoticamente. Por fim, confundir a taxa intrínseca $r$ com a taxa per capita realizada $r(1-N/K)$ leva a tempos de duplicação errados longe da baixa densidade.

## Conceitos relacionados

Esta aula se apoia no crescimento populacional exponencial. Ela fundamenta modelos de colheita, o efeito Allee, a competição de Lotka-Volterra e a equação de reação-difusão de Fisher-KPP.
