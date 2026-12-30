# Filtros digitais FIR de fase linear

Filtros de resposta ao impulso finita têm comprimento finito e podem atingir fase linear exata quando seus coeficientes são simétricos. Fase linear significa atraso de grupo constante e nenhuma distorção de fase da forma de onda transmitida. As respostas ao impulso ideais de passa-baixa são sequências sinc cujo truncamento e janelamento determinam o compromisso prático entre largura de transição e ondulação.

## Definição

Um filtro FIR de comprimento $L$ tem resposta ao impulso finita $h[0],\dots,h[L-1]$ e resposta em frequência $H(e^{j\Omega})=\sum_{n=0}^{L-1}h[n]e^{-j\Omega n}$. Ele tem fase linear quando os coeficientes satisfazem a simetria $h[n]=h[L-1-n]$ ou a antissimetria $h[n]=-h[L-1-n]$. Um FIR simétrico tem atraso de grupo constante $\tau=(L-1)/2$ amostras. A resposta ao impulso ideal de passa-baixa em tempo discreto com frequência de corte normalizada $f_c$ em ciclos por amostra é $h_{\mathrm{ideal}}[n]=2f_c\,\mathrm{sinc}(2f_c(n-M))$ centrada em $M$, com coeficiente central $2f_c$. Uma média móvel uniforme de comprimento $L$ amostrada em $f_s$ tem nulos espectrais em múltiplos não nulos de $f_s/L$.

## Simetria e atraso de grupo constante

Quando $h[n]=h[L-1-n]$, emparelhar cada termo $e^{-j\Omega n}$ com $e^{-j\Omega(L-1-n)}$ coloca $e^{-j\Omega(L-1)/2}$ em evidência e deixa uma função trigonométrica real. A fase é, portanto, linear com inclinação $-(L-1)/2$, e o atraso de grupo é $(L-1)/2$ amostras em todas as frequências. Comprimento ímpar dá um atraso inteiro, enquanto comprimento par dá um atraso de meia amostra.

## Coeficiente central do sinc passa-baixa

A resposta em frequência ideal de passa-baixa é igual a um em $|f|\le f_c$ e zero fora disso no intervalo fundamental de frequências, onde $f_c$ é medido em ciclos por amostra. Sua transformada inversa de Fourier em tempo discreto é uma sequência sinc com pico $2f_c$ no índice central. Truncar para um comprimento simétrico finito deixa o coeficiente central inalterado em $2f_c$ e determina a largura da faixa de passagem do projeto janelado.

## Nulos de frequência da média móvel

Uma média móvel de $L$ coeficientes tem todos os coeficientes iguais a $1/L$. Seu módulo é proporcional a $|\sin(\pi L f/f_s)/\sin(\pi f/f_s)|$, que se anula sempre que $L f/f_s$ é um inteiro não nulo. O primeiro nulo espectral positivo está, portanto, em $f_s/L$. Médias mais longas suprimem componentes de frequência mais alta com mais força, mas deslocam o primeiro nulo para baixo, estreitando a faixa de passagem.

## Dedução

Para a simetria, substitua $n'=L-1-n$ na soma da resposta em frequência e combine as exponenciais emparelhadas em cossenos: $e^{-j\Omega n}+e^{-j\Omega(L-1-n)}=2e^{-j\Omega(L-1)/2}\cos(\Omega(n-(L-1)/2))$. A exponencial comum é todo o fator de fase, o que prova o atraso de grupo constante. A transformada inversa ideal de passa-baixa integra $e^{j\Omega n}$ sobre a faixa de passagem, produzindo um sinc com largura de pico $2f_c$ em seu centro. Para coeficientes iguais, somar a série geométrica finita $\sum_{n=0}^{L-1}e^{-j\Omega n}$ dá um seno no numerador com zeros quando $L\Omega$ é múltiplo de $2\pi$.

## Exemplo resolvido

Um FIR simétrico de comprimento 9 tem atraso de grupo $(9-1)/2=4,00$ amostras. Um passa-baixa ideal com frequência de corte normalizada $f_c=0,3$ ciclos por amostra tem coeficiente central $2\times0,3=0,60$. Uma média móvel de 5 coeficientes amostrada em 20 kHz tem seu primeiro nulo espectral positivo em $20/5=4,00$ kHz.

## Contraexemplo

Um filtro FIR simétrico de comprimento par não pode implementar uma resposta passa-alta porque sua resposta em frequência na frequência de Nyquist $\Omega=\pi$ é forçada a zero. Por exemplo, os coeficientes simétricos de comprimento quatro $[1,2,2,1]$ dão $H(e^{j\pi})=1-2+2-1=0$. De modo mais geral, um filtro simétrico do Tipo II tem um nulo em $\Omega=\pi$, então um projeto passa-alta deve usar comprimento ímpar ou uma classe de simetria diferente.

### Erro comum

O erro comum é dar o atraso de grupo de um FIR de fase linear de comprimento $L$ como $L/2$ em vez de $(L-1)/2$, com diferença de meia amostra. Outro é supor que todo filtro FIR tem fase linear; valores de coeficientes arbitrários geralmente distorcem a fase. Por fim, a frequência de corte deve ser normalizada de forma consistente: ciclos por amostra e radianos por amostra diferem por $2\pi$.

## Conceitos relacionados

Esta aula se baseia em Janelamento finito e vazamento espectral e em Transformada Z e regiões de convergência discretas. Ela prepara Decimação, interpolação e reamostragem polifásica e Sistemas de fase mínima e passa-tudo.
