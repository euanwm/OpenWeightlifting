""" Checks all CSV files within the backend/event_data folder and that it
matches the Result dataclass """
import logging
import re
import sys
import json
import csv
from dataclasses import dataclass
from os import getcwd, listdir
from os.path import basename, join
from typing import Optional

@dataclass
class Result:
    """
    UNPACK IT BRO (*)\n
    UK and US entities use the same event result format
    """
    event: str
    date: str
    category: str
    lifter_name: str
    bodyweight: float
    snatch_1: float
    snatch_2: float
    snatch_3: float
    cj_1: float
    cj_2: float
    cj_3: float
    best_snatch: float = 0.0
    best_cj: float = 0.0
    total: float = 0.0

    def __post_init__(self):
        self.__catch_nones()
        self.best_snatch = self.__best_snatch()
        self.best_cj = self.__best_cj()
        self.total = self.__total()

    def __best_snatch(self):
        return max(0.0, self.snatch_1, self.snatch_2, self.snatch_3)

    def __best_cj(self):
        return max(0.0, self.cj_1, self.cj_2, self.cj_3)

    def __total(self):
        if self.best_snatch == 0.0 or self.best_cj == 0.0:
            return 0.0
        return self.best_snatch + self.best_cj

    def __catch_nones(self):
        for key, value in self.__dict__.items():
            if value is None:
                if key in ['snatch_1', 'snatch_2', 'snatch_3', 'cj_1', 'cj_2', 'cj_3']:
                    setattr(self, key, 0)

def load_result_csv_as_list(filepath: str) -> list:
    """Stuff"""
    results_list: list = []
    with open(filepath, "r", encoding='utf-8') as results_file:
        csv_read = csv.reader(results_file)
        for lines in csv_read:
            if lines[0][0] != "#":
                results_list.append(lines)
    return results_list[1::]  # Drops the header line

EVENT_DATA_PATH: str = "../event_data"
RULE_CHANGE_YEAR: int = 2005

def check_db() -> None:
    """ To be used as part of a GitHub action to check the database files are up-to-date """
    print("Checking database files...")
    fed_dir = [fed for fed in listdir(EVENT_DATA_PATH) if "." not in fed]
    if (arg_db := __single_database()) is not None:
        fed_dir = arg_db
    pass_test = True
    entry_counts: dict[str, int] = {}
    for fed in fed_dir:
        print(f"Checking {join(getcwd(), fed)} database")
        filepath = join(getcwd(), EVENT_DATA_PATH, fed)
        fed_pass, entry_count = check_files(filepath)
        entry_counts[basename(fed)] = entry_count
        if not fed_pass:
            pass_test = False
    __print_entry_summary(entry_counts)
    if not pass_test:
        print("TEST FAILED")
        sys.exit(1)  # Apparently needed for GitHub Actions
    elif pass_test:
        print("TEST PASSED")
        sys.exit(0)


def __print_entry_summary(entry_counts: dict[str, int]) -> None:
    """ Prints the final summary of the total distribution of entries across
    the checked databases """
    print("\nEntry distribution summary:")
    total_entries = 0
    for fed, count in sorted(entry_counts.items(), key=lambda item: item[1], reverse=True):
        print(f"  {fed}: {count} entries")
        total_entries += count
    print(f"  Total: {total_entries} entries across {len(entry_counts)} databases")

def __single_database() -> Optional[list[str]]:
    """ Checks the args passed to the script from the makefile """
    if len(sys.argv) == 2 and len(sys.argv[1]) > 0:
        print(f"Checking {sys.argv[1]} database")
        db_path = [join(getcwd(), EVENT_DATA_PATH, sys.argv[1])]
        return db_path
    else:
        return None

def __load_gender_cats() -> list:
    gender_cat_fname = "gender_categories.json"
    with open(gender_cat_fname, 'r', encoding='utf-8') as gender_cat_file:
        cat_dict: dict = json.load(gender_cat_file)
    # I am aware this is lazy but oh well
    cat_list = cat_dict["male"]
    cat_list.append(cat_dict["female"])
    return cat_list


def check_files(folder_path: str) -> tuple[bool, int]:
    """check_files() checks all CSV files within a folder and that it matches the
    Result dataclass. Returns whether the checks passed and the number of entries"""
    valid_categories = __load_gender_cats()
    number_of_non_conforming_categories = 0
    number_of_conforming_masters_categories = 0
    pass_test = True
    entry_count = 0
    for file in listdir(folder_path):
        csv_filepath = join(folder_path, file)
        file_data = load_result_csv_as_list(csv_filepath)
        entry_count += len(file_data)
        for entry in file_data:
            try:
                if entry := assign_dataclass(entry):
                    # check that entry date is YYYY-MM-DD
                    if not re.match(r"\d{4}-\d{2}-\d{2}", entry.date):
                        print(f"Date format incorrect for {entry}\nFile: {csv_filepath}")
                        pass_test = False
                    # check that the entry total is less than 500
                    if entry.total > 500:
                        print(f"Total format incorrect for {entry}\nFile: {csv_filepath}")
                        pass_test = False
                    # check that the total not a negative value
                    if entry.total < 0:
                        print(f"Total incorrect for {entry}\nFile: {csv_filepath}\n")
                        pass_test = False
                    # we're going to ignore any results prior to the change to rounded kilos because the rules were SO dumb
                    if int(entry.date[:4]) >= RULE_CHANGE_YEAR:
                        # check that the total is the sum of the best snatch and best clean & jerk
                        if entry.total > 0 and entry.total != entry.best_snatch + entry.best_cj:
                            print(f"Total incorrect for {entry}\nFile: {csv_filepath}\n")
                            pass_test = False
                    if entry.category not in valid_categories:
                        if "Masters" in entry.category and not partial_match(entry.category, valid_categories):
                            number_of_non_conforming_categories += 1
                        number_of_non_conforming_categories = number_of_non_conforming_categories + 1
            except ValueError:
                pass_test = False
                print(f"Error in file: {csv_filepath}")
    print("Non-conforming categories:", number_of_non_conforming_categories)
    print("Non-conforming masters categories:", number_of_conforming_masters_categories)
    return pass_test, entry_count

def partial_match(category: str, valid_categories: list) -> bool:
    for cat in valid_categories:
        if cat.find(category):
            return True
    return False

def assign_dataclass(data: list) -> Result:
    """ Assigns the data to the Result dataclass """
    try:
        to_return = Result(
            event=data[0],
            date=str(data[1]),
            category=data[2],
            lifter_name=data[3],
            bodyweight=float(data[4]),
            snatch_1=float(data[5]),
            snatch_2=float(data[6]),
            snatch_3=float(data[7]),
            cj_1=float(data[8]),
            cj_2=float(data[9]),
            cj_3=float(data[10]),
            best_snatch=float(data[11]),
            best_cj=float(data[12]),
            total=float(data[13]),
        )
        return to_return
    except ValueError as ex:
        print(f"Issue with {data}\nException raised: {ex}")
        raise ValueError from ex


if __name__ == '__main__':
    logging.basicConfig(level=logging.INFO)
    check_db()
