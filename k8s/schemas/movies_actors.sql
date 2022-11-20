CREATE TABLE movies (
    id INT NOT NULL AUTO_INCREMENT,
    title VARCHAR(255) NOT NULL,
    release_date DATE NOT NULL,
    PRIMARY KEY(id)
);

INSERT INTO movies (id, title, release_date)
VALUES (1, "Mrs. Doubtfire", "1993-08-01"),
(2, "Jumanji", "1995-12-15"),
(3, "Jumanji", "2017-12-20"),
(4, "Jungle Cruise", "2021-06-30");

CREATE TABLE actors (
    id INT NOT NULL AUTO_INCREMENT,
    first_name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    date_of_birth DATE NOT NULL,
    PRIMARY KEY(id)
);

INSERT INTO actors (id, first_name, last_name, date_of_birth)
VALUES (1, "Robin", "Williams", "1951-01-01"),
(2, "Dwayne", "Johnson", "1972-05-02"),
(3, "Karen", "Gillan", "1987-11-28");
-- Robin Williams actors{id=2}

CREATE TABLE movies_actors (
    movies_id INT NOT NULL,
    actors_id INT NOT NULL,
    PRIMARY KEY(movies_id, actors_id)
);

INSERT INTO movies_actors (movies_id, actors_id)
VALUES 
(1, 1),
(2, 1),
(3,2),
(3,3),
(4,2);