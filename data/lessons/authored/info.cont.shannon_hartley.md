# Canais de banda limitada e o teorema de Shannon-Hartley

O teorema de Shannon-Hartley traduz a capacidade AWGN em tempo discreto para uma fórmula contínua de largura de banda e potência de forma de onda. Ele fornece a taxa de bits confiável máxima de um canal de banda limitada com ruído gaussiano aditivo para uma dada relação sinal-ruído.

## Canal de forma de onda de banda limitada e amostragem

Um canal de tempo contínuo tem banda limitada à largura de banda $B$ hertz quando sua resposta em frequência se anula fora de $[-B,B]$. Pelo teorema da amostragem, um sinal de banda limitada a $B$ é determinado por $2B$ amostras reais por segundo. Se o canal adiciona ruído gaussiano branco com densidade espectral de potência $N_0/2$ sobre a banda, a potência do ruído na banda é $N=N_0 B$ e cada uma das $2B$ dimensões reais por segundo tem variância de ruído $N/(2B)$. A restrição de potência média de sinal $S$ distribui-se como $S/(2B)$ por dimensão real.

## Dedução da fórmula de Shannon-Hartley

Cada dimensão real é um canal AWGN com potência de sinal $S/(2B)$ e variância de ruído $N/(2B)$, de modo que sua capacidade é
$$\tfrac12\log_2\left(1+\frac{S}{N}\right)\text{ bits por dimensão}.$$
Multiplicando por $2B$ dimensões por segundo, obtém-se
$$C=B\log_2\left(1+\frac SN\right)\text{ bits por segundo}.$$
A eficiência espectral é $C/B=\log_2(1+S/N)$ bits por segundo por hertz. Quando o ruído é branco e a potência de sinal é fixa, $N=N_0B$ cresce com a largura de banda, de modo que a capacidade tende a $S/N_0\log_2 e$ quando $B\to\infty$, em vez de crescer sem limite.

## Largura de banda, potência e taxa necessária

Resolvendo para a largura de banda, obtém-se a largura de banda mínima necessária para uma taxa de bits alvo $R$ e uma SNR:
$$B_{\min}=\frac{R}{\log_2(1+S/N)}.$$
Aumentar a largura de banda com potência de sinal fixa aumenta a capacidade menos que linearmente, porque a largura de banda também admite mais ruído. Aumentar a potência de sinal aumenta $\log_2(1+S/N)$, que cresce logaritmicamente para SNR grande. A fórmula pressupõe limitação de banda ideal do tipo parede de tijolos, ruído gaussiano e codificação arbitrariamente potente com blocos longos e sem restrição de atraso.

## Exemplo resolvido

Considere um canal de banda limitada com largura de banda $B=1000$ Hz e relação sinal-ruído $S/N=15$. Sua capacidade é
$$C=1000\log_2(1+15)=1000\cdot 4=4000\text{ bits por segundo}.$$
A eficiência espectral é $C/B=4$ bits por segundo por hertz. Se o requisito é $R=8000$ bits por segundo com SNR $S/N=3$, então $\log_2(1+3)=2$ e a largura de banda necessária é
$$B=\frac{8000}{2}=4000\text{ Hz}.$$
Dobrar a largura de banda de 1000 Hz para 2000 Hz com potência de sinal fixa e densidade espectral de ruído constante altera a razão $S/N$ porque $N=N_0B$ dobra, de modo que a capacidade não simplesmente dobra.

## Contraexemplo

A fórmula não permite crescimento arbitrário da capacidade apenas pela largura de banda. Fixe a potência de sinal $S$ e a densidade espectral de ruído $N_0$ de modo que $N=N_0B$. Então, quando $B\to\infty$, a capacidade $B\log_2(1+S/(N_0B))$ tende a $(S/N_0)\log_2 e\approx 1{,}4427\,S/N_0$, um limite finito. Afirmar que uma largura de banda infinitamente ampla fornece capacidade infinita com potência finita contradiz o compromisso entre potência e largura de banda e o limite de Shannon sobre a energia por bit.

### Erro comum

Um erro comum é inserir decibéis diretamente para $S/N$ ou misturar largura de banda em quilohertz com taxa em bits por segundo sem conversão de unidades. Outro erro é supor que $N$ é fixo quando a largura de banda muda em um modelo de ruído branco; para densidade espectral fixa, a potência total de ruído escala com a largura de banda, que é exatamente o que produz o limite finito de largura de banda infinita.

## Conceitos relacionados

Esta aula baseia-se nos conceitos de capacidade AWGN e de frequência de Fourier e leva aos compromissos entre potência e largura de banda e a canais paralelos seletivos em frequência.
